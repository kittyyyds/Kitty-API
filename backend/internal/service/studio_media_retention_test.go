package service

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

// Minimal valid 1x1 PNG bytes.
var testStudioMediaPNG = []byte{
	0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
	0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
	0xDE, 0x00, 0x00, 0x00, 0x0C, 0x49, 0x44, 0x41,
	0x54, 0x08, 0xD7, 0x63, 0xF8, 0xCF, 0xC0, 0x00,
	0x00, 0x03, 0x01, 0x01, 0x00, 0x18, 0xDD, 0x8D,
	0xB0, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4E,
	0x44, 0xAE, 0x42, 0x60, 0x82,
}

// Minimal MP4 header bytes (ftypisom).
var testStudioMediaMP4 = []byte{
	0x00, 0x00, 0x00, 0x18, 'f', 't', 'y', 'p',
	'i', 's', 'o', 'm', 0x00, 0x00, 0x02, 0x00,
	'i', 's', 'o', 'm', 'i', 's', 'o', '2',
	'm', 'p', '4', '1', 0x00, 0x00, 0x00, 0x08,
}

type studioMediaBalanceInvalidatorStub struct {
	calledUserIDs []int64
}

func (s *studioMediaBalanceInvalidatorStub) InvalidateUserBalance(_ context.Context, userID int64) error {
	s.calledUserIDs = append(s.calledUserIDs, userID)
	return nil
}

type studioMediaAuthInvalidatorStub struct {
	calledUserIDs []int64
}

func (s *studioMediaAuthInvalidatorStub) InvalidateAuthCacheByKey(context.Context, string) {}
func (s *studioMediaAuthInvalidatorStub) InvalidateAuthCacheByUserID(_ context.Context, userID int64) {
	s.calledUserIDs = append(s.calledUserIDs, userID)
}
func (s *studioMediaAuthInvalidatorStub) InvalidateAuthCacheByGroupID(context.Context, int64) {}

func newTestStudioMediaService(t *testing.T, db *sql.DB, now time.Time) *StudioMediaRetentionService {
	t.Helper()
	cfg := &config.Config{
		Pricing: config.PricingConfig{DataDir: t.TempDir()},
		JWT:     config.JWTConfig{Secret: "test-jwt-secret-for-studio-media-retention-123456"},
	}
	svc := NewStudioMediaRetentionService(db, cfg, nil, nil)
	svc.now = func() time.Time { return now }
	return svc
}

func expectStudioMediaSchema(mock sqlmock.Sqlmock) {
	mock.ExpectExec(`CREATE TABLE IF NOT EXISTS studio_media_assets`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`CREATE INDEX IF NOT EXISTS idx_studio_media_assets_user_kind_created`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`CREATE INDEX IF NOT EXISTS idx_studio_media_assets_expires_at`).WillReturnResult(sqlmock.NewResult(0, 0))
}

func TestStudioMediaHMACSigningAndVerification(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	svc := newTestStudioMediaService(t, nil, now)

	expiresAt := now.Add(2 * time.Hour)
	signedURL := svc.SignContentURL("asset-abc", 42, expiresAt)

	u, err := url.Parse(signedURL)
	require.NoError(t, err)
	require.Equal(t, "/api/v1/studio/media/asset-abc/content", u.Path)
	exp, err := strconv.ParseInt(u.Query().Get("exp"), 10, 64)
	require.NoError(t, err)
	sig := u.Query().Get("sig")
	require.NotEmpty(t, sig)
	require.Equal(t, expiresAt.Unix(), exp)

	// Valid signature passes
	require.True(t, svc.VerifyContentSignature("asset-abc", 42, exp, sig, now))

	// Tampered assetID fails
	require.False(t, svc.VerifyContentSignature("asset-other", 42, exp, sig, now))

	// Tampered userID fails
	require.False(t, svc.VerifyContentSignature("asset-abc", 99, exp, sig, now))

	// Tampered exp fails
	require.False(t, svc.VerifyContentSignature("asset-abc", 42, exp+60, sig, now))

	// Tampered signature fails
	require.False(t, svc.VerifyContentSignature("asset-abc", 42, exp, "00"+sig[2:], now))

	// Expired signature fails
	require.False(t, svc.VerifyContentSignature("asset-abc", 42, exp, sig, expiresAt.Add(time.Second)))

	// Long retention (> 24h) caps URL exp to now + 24h
	longExp := now.Add(72 * time.Hour)
	longURL := svc.SignContentURL("asset-long", 42, longExp)
	lu, err := url.Parse(longURL)
	require.NoError(t, err)
	cappedExp, err := strconv.ParseInt(lu.Query().Get("exp"), 10, 64)
	require.NoError(t, err)
	require.Equal(t, now.Add(24*time.Hour).Unix(), cappedExp)
}

func TestStudioMediaSSRFProtection(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	svc := newTestStudioMediaService(t, nil, now)
	svc.lookupIP = func(_ context.Context, host string) ([]net.IPAddr, error) {
		switch host {
		case "cdn.public-example.test":
			return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
		case "rebind.private.test":
			return []net.IPAddr{{IP: net.ParseIP("10.0.0.5")}}, nil
		case "mixed.private.test":
			return []net.IPAddr{
				{IP: net.ParseIP("93.184.216.34")},
				{IP: net.ParseIP("192.168.1.10")},
			}, nil
		case "v6-mapped.test":
			return []net.IPAddr{{IP: net.ParseIP("::ffff:127.0.0.1")}}, nil
		default:
			return nil, errors.New("nxdomain")
		}
	}

	blockedURLs := []string{
		"http://cdn.public-example.test/a.png", // non-HTTPS strictly rejected
		"file:///etc/passwd",
		"https://localhost/a.png",
		"https://127.0.0.1/a.png",
		"https://127.0.0.2/a.png",
		"https://10.1.2.3/a.png",
		"https://172.16.0.1/a.png",
		"https://192.168.0.1/a.png",
		"https://169.254.169.254/latest/meta-data/",
		"https://100.64.0.1/a.png",
		"https://0.0.0.0/a.png",
		"https://[::1]/a.png",
		"https://[fc00::1]/a.png",
		"https://[fe80::1]/a.png",
		"https://[fec0::1]/a.png",
		"https://[64:ff9b::7f00:1]/a.png",
		"https://[::ffff:127.0.0.1]/a.png",
		"https://192.0.2.1/a.png",
		"https://198.18.0.1/a.png",
		"https://metadata.google.internal/computeMetadata/v1/",
		"https://service.local/a.png",
		"https://rebind.private.test/a.png",
		"https://mixed.private.test/a.png",
		"https://v6-mapped.test/a.png",
		"https://user:pass@cdn.public-example.test/a.png",
	}
	for _, raw := range blockedURLs {
		err := svc.ValidateSourceURL(context.Background(), raw)
		require.ErrorIs(t, err, ErrStudioMediaInvalidURL, "expected URL to be blocked: %s", raw)
	}

	require.NoError(t, svc.ValidateSourceURL(context.Background(), "https://cdn.public-example.test/image.png"))
	require.NoError(t, svc.ValidateSourceURL(context.Background(), "https://93.184.216.34/image.png"))
}

func TestStudioMediaMIMEAndSizeValidation(t *testing.T) {
	// Valid PNG for image
	mt, ext, err := ValidateStudioMediaMIME(StudioMediaKindImage, "image/png", testStudioMediaPNG)
	require.NoError(t, err)
	require.Equal(t, "image/png", mt)
	require.Equal(t, ".png", ext)

	// Valid MP4 for video
	mt, ext, err = ValidateStudioMediaMIME(StudioMediaKindVideo, "video/mp4", testStudioMediaMP4)
	require.NoError(t, err)
	require.Equal(t, "video/mp4", mt)
	require.Equal(t, ".mp4", ext)

	// Valid AVIF for image
	avifHead := []byte{0x00, 0x00, 0x00, 0x1C, 'f', 't', 'y', 'p', 'a', 'v', 'i', 'f', 0, 0, 0, 0}
	mt, ext, err = ValidateStudioMediaMIME(StudioMediaKindImage, "", avifHead)
	require.NoError(t, err)
	require.Equal(t, "image/avif", mt)
	require.Equal(t, ".avif", ext)

	// Valid WebM for video
	webmHead := []byte{0x1A, 0x45, 0xDF, 0xA3, 0x9F, 0x42, 0x86, 0x81}
	mt, ext, err = ValidateStudioMediaMIME(StudioMediaKindVideo, "", webmHead)
	require.NoError(t, err)
	require.Equal(t, "video/webm", mt)
	require.Equal(t, ".webm", ext)

	// Reject SVG
	_, _, err = ValidateStudioMediaMIME(StudioMediaKindImage, "image/svg+xml", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
	require.ErrorIs(t, err, ErrStudioMediaInvalidMIME)

	// Reject HTML disguised as PNG
	_, _, err = ValidateStudioMediaMIME(StudioMediaKindImage, "image/png", []byte(`<!DOCTYPE html><html><script>alert(1)</script></html>`))
	require.ErrorIs(t, err, ErrStudioMediaInvalidMIME)

	// Reject BOM-prefixed SVG, HTML comment + NUL byte disguised as PNG, fake QuickTime ASCII prefix, and arbitrary binary declared as PNG
	_, _, err = ValidateStudioMediaMIME(StudioMediaKindImage, "image/png", append([]byte{0xEF, 0xBB, 0xBF}, []byte(`<svg onload=alert(1)>`)...))
	require.ErrorIs(t, err, ErrStudioMediaInvalidMIME)
	_, _, err = ValidateStudioMediaMIME(StudioMediaKindImage, "image/png", []byte("<!--\x00--><svg><script>alert(1)</script></svg>"))
	require.ErrorIs(t, err, ErrStudioMediaInvalidMIME)
	_, _, err = ValidateStudioMediaMIME(StudioMediaKindVideo, "video/quicktime", []byte("1234free<script>alert(1)</script>"))
	require.ErrorIs(t, err, ErrStudioMediaInvalidMIME)
	_, _, err = ValidateStudioMediaMIME(StudioMediaKindImage, "image/png", []byte{0x7F, 'E', 'L', 'F', 0x02, 0x01, 0x01, 0x00})
	require.ErrorIs(t, err, ErrStudioMediaInvalidMIME)

	// Reject JS
	_, _, err = ValidateStudioMediaMIME(StudioMediaKindImage, "application/javascript", []byte(`alert(1)`))
	require.ErrorIs(t, err, ErrStudioMediaInvalidMIME)

	// Reject kind mismatch (PNG under video, MP4 under image)
	_, _, err = ValidateStudioMediaMIME(StudioMediaKindVideo, "image/png", testStudioMediaPNG)
	require.ErrorIs(t, err, ErrStudioMediaInvalidMIME)
	_, _, err = ValidateStudioMediaMIME(StudioMediaKindImage, "video/mp4", testStudioMediaMP4)
	require.ErrorIs(t, err, ErrStudioMediaInvalidMIME)

	// Reject oversized file on atomic write
	svc := newTestStudioMediaService(t, nil, time.Now().UTC())
	_, err = svc.writeFileAtomic("too-big.png", bytes.NewReader(bytes.Repeat([]byte("a"), 128)), 64)
	require.ErrorIs(t, err, ErrStudioMediaTooLarge)
	_, statErr := os.Stat(filepath.Join(svc.StorageDir(), "too-big.png"))
	require.True(t, os.IsNotExist(statErr))
}

func TestStudioMediaTTLAndPricingConstants(t *testing.T) {
	require.Equal(t, 2, StudioMediaDefaultRetentionHours(StudioMediaKindImage))
	require.Equal(t, 2*time.Hour, StudioMediaDefaultRetentionDuration(StudioMediaKindImage))
	require.Equal(t, 0.01, StudioMediaExtendPricePerDay(StudioMediaKindImage))

	require.Equal(t, 12, StudioMediaDefaultRetentionHours(StudioMediaKindVideo))
	require.Equal(t, 12*time.Hour, StudioMediaDefaultRetentionDuration(StudioMediaKindVideo))
	require.Equal(t, 0.10, StudioMediaExtendPricePerDay(StudioMediaKindVideo))
}

func TestStudioMediaArchiveExtendAndSweepLifecycle(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	svc := newTestStudioMediaService(t, db, now)
	balStub := &studioMediaBalanceInvalidatorStub{}
	authStub := &studioMediaAuthInvalidatorStub{}
	svc.billingCache = balStub
	svc.authCacheInvalidator = authStub

	// 1. Archive via data_url
	expectStudioMediaSchema(mock)
	mock.ExpectExec(`INSERT INTO studio_media_assets`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(testStudioMediaPNG)
	asset, err := svc.Archive(context.Background(), StudioMediaArchiveInput{
		UserID:    7,
		Kind:      StudioMediaKindImage,
		JobID:     "job-1",
		Model:     "gpt-image-1",
		Prompt:    "a cat",
		GroupID:   3,
		GroupName: "Line 1",
		Params:    map[string]any{"size": "1024x1024"},
		DataURL:   dataURL,
	})
	require.NoError(t, err)
	require.NotEmpty(t, asset.ID)
	require.Equal(t, StudioMediaKindImage, asset.Kind)
	require.Equal(t, "image/png", asset.MimeType)
	require.Equal(t, int64(len(testStudioMediaPNG)), asset.SizeBytes)
	require.Equal(t, 2, asset.DefaultRetentionHours)
	require.Equal(t, 0.01, asset.ExtendPricePerDay)
	require.Equal(t, now.Add(2*time.Hour).Format(time.RFC3339), asset.ExpiresAt)
	require.Equal(t, int64(7200), asset.RemainingSeconds)

	fileName := asset.ID + ".png"
	fullPath := filepath.Join(svc.StorageDir(), fileName)
	_, statErr := os.Stat(fullPath)
	require.NoError(t, statErr, "archived media file must exist on disk")

	// 2. Extend success (+2 days image => $0.02)
	extendedExp := now.Add(2*time.Hour + 48*time.Hour)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT id, user_id, job_id, kind, model, prompt, group_id, group_name`).
		WithArgs(asset.ID, int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "job_id", "kind", "model", "prompt", "group_id", "group_name",
			"params_json", "mime_type", "file_name", "size_bytes", "created_at", "expires_at",
			"extended_days", "extension_spent",
		}).AddRow(
			asset.ID, int64(7), "job-1", "image", "gpt-image-1", "a cat", int64(3), "Line 1",
			[]byte(`{"size":"1024x1024"}`), "image/png", fileName, int64(len(testStudioMediaPNG)),
			now, now.Add(2*time.Hour), 0, 0.0,
		))
	mock.ExpectQuery(`UPDATE users\s+SET balance = balance - \$1`).
		WithArgs(0.02, int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(9.98))
	mock.ExpectQuery(`UPDATE studio_media_assets\s+SET expires_at`).
		WithArgs(2, 0.02, asset.ID, int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"expires_at", "extended_days", "extension_spent"}).
			AddRow(extendedExp, 2, 0.02))
	mock.ExpectCommit()

	extRes, err := svc.Extend(context.Background(), 7, asset.ID, 2)
	require.NoError(t, err)
	require.Equal(t, 2, extRes.Days)
	require.Equal(t, 0.02, extRes.Charged)
	require.Equal(t, 9.98, extRes.NewBalance)
	require.Equal(t, 2, extRes.Asset.ExtendedDays)
	require.Equal(t, 0.02, extRes.Asset.ExtensionSpent)
	require.Equal(t, []int64{7}, balStub.calledUserIDs)
	require.Equal(t, []int64{7}, authStub.calledUserIDs)

	// 3. Extend insufficient balance -> 400 ErrStudioInsufficientBalance
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT id, user_id, job_id, kind, model, prompt, group_id, group_name`).
		WithArgs(asset.ID, int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "job_id", "kind", "model", "prompt", "group_id", "group_name",
			"params_json", "mime_type", "file_name", "size_bytes", "created_at", "expires_at",
			"extended_days", "extension_spent",
		}).AddRow(
			asset.ID, int64(7), "job-1", "image", "gpt-image-1", "a cat", int64(3), "Line 1",
			[]byte(`{}`), "image/png", fileName, int64(len(testStudioMediaPNG)),
			now, now.Add(2*time.Hour), 0, 0.0,
		))
	mock.ExpectQuery(`UPDATE users\s+SET balance = balance - \$1`).
		WithArgs(0.01, int64(7)).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	_, err = svc.Extend(context.Background(), 7, asset.ID, 1)
	require.ErrorIs(t, err, ErrStudioInsufficientBalance)
	require.Contains(t, err.Error(), "余额不足，续期需要 $0.01")

	// 4. SweepExpired unlinks expired file from disk
	mock.ExpectQuery(`DELETE FROM studio_media_assets`).
		WithArgs(studioMediaSweepBatchSize).
		WillReturnRows(sqlmock.NewRows([]string{"file_name"}).AddRow(fileName))

	removed, err := svc.SweepExpired(context.Background())
	require.NoError(t, err)
	require.Equal(t, 1, removed)
	_, statErr = os.Stat(fullPath)
	require.True(t, os.IsNotExist(statErr), "expired file must be unlinked from disk")

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStudioMediaPathTraversalAndNilDBGraceful(t *testing.T) {
	svc := newTestStudioMediaService(t, nil, time.Now().UTC())

	// Nil DB returns graceful error / no-op without panic
	_, err := svc.List(context.Background(), 1, "")
	require.ErrorIs(t, err, ErrStudioMediaUnavailable)
	n, err := svc.SweepExpired(context.Background())
	require.NoError(t, err)
	require.Equal(t, 0, n)
	svc.Start()
	svc.Stop()

	// Path traversal names rejected
	for _, bad := range []string{"", "../secret.png", "..\\secret.png", "a/b.png", "a\\b.png", ".."} {
		_, pathErr := svc.resolveSafeFilePath(bad)
		require.Error(t, pathErr, "expected path traversal rejection for %q", bad)
	}
}
