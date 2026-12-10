<template>
  <svg
    :class="['kitty-mascot', 'kitty-mascot--editorial', `kitty-mascot--${variant}`]"
    v-studio-greeting
    :style="svgStyle"
    viewBox="0 0 112 96"
    fill="none"
    stroke="currentColor"
    stroke-width="1.75"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <g class="studio-greeting-art">
      <g class="mascot-figure">
        <!-- 1. coffee: sleek editorial cat holding ceramic espresso cup with vermilion steam & collar tag -->
        <g v-if="canonical === 'coffee'">
          <path class="ed-hatch" d="M22 86h68M30 89.5h52" />
          <path class="ed-paper" d="M35 84c-1.5-15 2-29 10-35h22c8 6 11.5 20 10 35H35Z" />
          <path class="ed-tail" d="M76 76c11-2 17-10 15-19-1.5-6.5-7-8.5-9.5-4.5" />
          <path class="ed-paper" d="M36 37l-4-16 14 7.5c6-2.2 14-2.2 20 0L80 21l-4 16c3.5 5 4.2 12 1 17.5C73 61 65 63.5 56 63.5S39 61 35 54.5c-3.2-5.5-2.5-12.5 1-17.5Z" />
          <path class="ed-fine" d="M37 33l-1.5-7.5 6.8 3.6M75 33l1.5-7.5-6.8 3.6" />
          <path class="ed-fine" d="M52 28.5v4.5M56 27.5v5.5M60 28.5v4.5" />
          <path class="ed-ink-line" d="M44 44.5c2-2.2 5-2.2 7 0M61 44.5c2-2.2 5-2.2 7 0" />
          <polygon class="ed-accent-fill" points="54,48 58,48 56,50.5" />
          <path class="ed-fine" d="M56 50.5v2.2c-1.8 2-4.8 1.5-5.6-.3M56 52.7c1.8 2 4.8 1.5 5.6-.3" />
          <path class="ed-fine" d="M33 46.5l-9-1.5M33 50.5l-10 1M79 46.5l9-1.5M79 50.5l10 1" />
          <path class="ed-accent" stroke-width="2" d="M42 61.5c5.5 2.8 22.5 2.8 28 0" />
          <circle class="ed-accent-fill" cx="56" cy="65.2" r="2.6" />
          <!-- Ceramic cup held in front -->
          <path class="ed-paper" d="M45 68h22v12c0 4.5-4.8 7-11 7s-11-2.5-11-7V68Z" />
          <path class="ed-ink-line" d="M67 71h3.5a4 4 0 0 1 0 8H67" />
          <path class="ed-accent-fill" d="M49 72h14v2.4H49Z" />
          <path class="ed-paper" d="M42 72.5c3.5-1.5 6.5 1 6.5 4.2s-3 4.8-6.5 3.6M70 72.5c-3.5-1.5-6.5 1-6.5 4.2s3 4.8 6.5 3.6" />
          <path class="ed-accent" stroke-width="1.4" d="M51 19c-2-3.5 2-6 0-9.5M58 17c-2-3.5 2-6 0-9.5" />
        </g>

        <!-- 2. sleepy: curled editorial cat sleeping on book/cushion with floating ink Zzz -->
        <g v-else-if="canonical === 'sleepy'">
          <path class="ed-hatch" d="M16 84h80M24 87.5h64" />
          <path class="ed-paper" d="M18 74c0-7 16-11 38-11s38 4 38 11c0 6-16 9.5-38 9.5S18 80 18 74Z" />
          <path class="ed-fine" d="M26 75c14 3.5 46 3.5 60 0" />
          <!-- Curled body -->
          <path class="ed-paper" d="M25 69c0-15 12-26 30-26 16 0 28 9 28 21 0 7.5-7 12-26 12-19 0-32-1-32-7Z" />
          <path class="ed-hatch" d="M58 47c4 4 6 10 5 16M64 49c3.5 4 5 9 4 14M70 53c2.5 3 3.5 7 3 11" />
          <!-- Sleeping head tucked left -->
          <path class="ed-paper" d="M26 52l-1.5-11 10 5c4-1.5 10-1.5 14 0l10-5-1.5 11c2.5 4 2.2 10-1 14-3.5 4.2-9 6-14.5 6S30.5 70.2 27 66c-3.2-4-3.5-10-1-14Z" />
          <path class="ed-fine" d="M32 58c2.2 2 5 2 7 0M44 58c2.2 2 5 2 7 0" />
          <polygon class="ed-accent-fill" points="40,61.5 43,61.5 41.5,63.5" />
          <path class="ed-fine" d="M24 58l-7-1M24 62l-7 1.5" />
          <path class="ed-accent" stroke-width="1.8" d="M79 68c8-1.5 10.5-8 5-12-3.5-2.5-9-1-11 2.5" />
          <g class="dream-z dream-z--near"><path d="M72 30h8l-7.5 8h8" /></g>
          <g class="dream-z dream-z--mid"><path d="M82 18h6.5l-6 6.5h6.5" /></g>
          <g class="dream-z dream-z--far"><path d="M90 10h5l-4.5 5h5" /></g>
        </g>

        <!-- 3. key: poised cat holding an ornate brass-vermilion skeleton key -->
        <g v-else-if="canonical === 'key'">
          <path class="ed-hatch" d="M18 86h76" />
          <path class="ed-paper" d="M23 84c0-15 3.5-28 11-33h18c7.5 5 11 18 11 33H23Z" />
          <path class="ed-paper" d="M25 36l-3-14 12.5 6.8c5.5-2 12-2 17 0L64 22l-3 14c3 4.5 3.5 11 .8 16C58.5 58 51.5 60 43 60s-15.5-2-18.8-8c-2.7-5-2.2-11.5.8-16Z" />
          <path class="ed-fine" d="M26 32l-1-6 5.5 3M60 32l1-6-5.5 3" />
          <circle class="ed-ink-fill" cx="35.5" cy="43" r="2.1" />
          <circle class="ed-ink-fill" cx="50.5" cy="43" r="2.1" />
          <polygon class="ed-accent-fill" points="41.5,47 44.5,47 43,49.5" />
          <path class="ed-fine" d="M43 49.5v2c-1.5 1.8-4 1.4-4.8-.2M43 51.5c1.5 1.8 4 1.4 4.8-.2" />
          <path class="ed-fine" d="M22 45l-7-1M22 49l-7.5 1" />
          <!-- Ornate skeleton key held upright on right -->
          <g class="ed-key">
            <circle class="ed-paper" cx="81" cy="28" r="11" stroke-width="2" />
            <circle class="ed-accent" cx="81" cy="28" r="5" stroke-width="1.6" />
            <path d="M81 39v41" stroke-width="2.2" />
            <path d="M81 67h10M81 74h7.5" stroke-width="2" />
            <path class="ed-accent" stroke-width="1.5" d="M81 51c5 1 9 5 8 10" />
            <circle class="ed-accent-fill" cx="89" cy="62" r="2.3" />
          </g>
          <!-- Extended paw gripping shaft -->
          <path class="ed-paper" d="M58 63c7-3 17-3 22-1 3.5 1.5 3.5 6.5 0 8-5 2-15 1-22-1" />
          <path class="ed-fine" d="M77 62v7" />
        </g>

        <!-- 4. owl / analytics: bespectacled cat scholar pointing at editorial chart board -->
        <g v-else-if="canonical === 'owl'">
          <path class="ed-hatch" d="M16 86h80" />
          <!-- Editorial chart frame on left -->
          <rect class="ed-paper" x="15" y="24" width="44" height="54" rx="4" />
          <path class="ed-fine" d="M21 34h16M21 69h32" />
          <rect class="ed-hatch-fill" x="23" y="57" width="6" height="12" rx="1" />
          <rect class="ed-hatch-fill" x="33" y="49" width="6" height="20" rx="1" />
          <rect class="ed-accent-fill" x="43" y="40" width="6" height="29" rx="1" />
          <path class="ed-accent" stroke-width="1.7" d="M23 51l10-7 7 3 8-12" />
          <circle class="ed-accent-fill" cx="48" cy="35" r="2.3" />
          <!-- Scholar cat on right -->
          <path class="ed-paper" d="M58 84c0-13 3-24 9.5-29h17C91 60 94 71 94 84H58Z" />
          <path class="ed-paper" d="M60 39l-2.5-13 11.5 6.2c5-1.8 11-1.8 16 0L96.5 26 94 39c2.8 4.2 3.2 10 .8 14.5C91.5 59 85 61 77 61s-14.5-2-17.8-7.5c-2.4-4.5-2-10.3.8-14.5Z" />
          <!-- Round wire spectacles -->
          <circle class="ed-paper" cx="69.5" cy="45.5" r="5.2" stroke-width="1.5" />
          <circle class="ed-paper" cx="84.5" cy="45.5" r="5.2" stroke-width="1.5" />
          <path d="M74.7 45.5h4.6" stroke-width="1.5" />
          <circle class="ed-ink-fill" cx="69.5" cy="45.5" r="1.7" />
          <circle class="ed-ink-fill" cx="84.5" cy="45.5" r="1.7" />
          <polygon class="ed-accent-fill" points="75.5,51 78.5,51 77,53" />
          <path class="ed-fine" d="M73.5 55.5c2 1.4 5 1.4 7 0" />
          <!-- Pointer wand -->
          <path class="ed-accent" stroke-width="1.6" d="M62 66L49 46" />
          <path class="ed-paper" d="M57 65c3-2.5 7.5-1.5 8 2s-2.5 6-6.5 5" />
        </g>

        <!-- 5. radar / ops: cat operator peering over an oscilloscope with vermilion signal -->
        <g v-else-if="canonical === 'radar'">
          <path class="ed-hatch" d="M16 86h80" />
          <!-- Antenna atop head -->
          <path d="M56 26V14" stroke-width="1.6" />
          <circle class="ed-accent-fill" cx="56" cy="12" r="3" />
          <path class="ed-accent" stroke-width="1.3" d="M48 13c-3 2.5-3 6 0 8.5M64 13c3 2.5 3 6 0 8.5" />
          <!-- Cat head peeking above console -->
          <path class="ed-paper" d="M36 37l-3-13 13 6.5c6-2 14-2 20 0l13-6.5-3 13c3 4 3.5 10 1 15H35c-2.5-5-2-11 1-15Z" />
          <circle class="ed-ink-fill" cx="47.5" cy="41.5" r="2" />
          <circle class="ed-ink-fill" cx="64.5" cy="41.5" r="2" />
          <polygon class="ed-accent-fill" points="54.5,45 57.5,45 56,47.2" />
          <path class="ed-fine" d="M33 43l-7-1M79 43l7-1" />
          <!-- Oscilloscope housing -->
          <rect class="ed-paper" x="21" y="51" width="70" height="33" rx="6" />
          <rect class="ed-screen" x="27" y="56.5" width="44" height="22" rx="3" />
          <path class="ed-fine" d="M27 67.5h44M49 56.5v22" opacity="0.35" />
          <path class="ed-accent" stroke-width="2" d="M30 68h9l4.5-8 5 14 4.5-9 3.5 3h11" />
          <!-- Dials on right -->
          <circle class="ed-paper" cx="81" cy="63" r="4" />
          <path d="M81 63l2.2-2.2" stroke-width="1.4" />
          <circle class="ed-accent-fill" cx="81" cy="73.5" r="2.2" />
          <!-- Paws resting on top rim -->
          <path class="ed-paper" d="M32 51c0-3.5 3-5.5 6-5.5s6 2 6 5.5H32ZM68 51c0-3.5 3-5.5 6-5.5s6 2 6 5.5H68Z" />
        </g>

        <!-- 6. voucher: cat peeking over perforated editorial ticket stub with red stamp -->
        <g v-else-if="canonical === 'voucher'">
          <path class="ed-hatch" d="M16 86h80" />
          <!-- Cat head peeking behind ticket -->
          <path class="ed-paper" d="M37 33l-3-14 13 7c5.5-2 12.5-2 18 0l13-7-3 14c3 4 3.5 9.5 1.5 14H35.5c-2-4.5-1.5-10 1.5-14Z" />
          <path class="ed-fine" d="M38 29l-1-6 5.5 3M74 29l1-6-5.5 3" />
          <path class="ed-ink-line" d="M45 38.5c2-2 4.8-2 6.8 0M60.2 38.5c2-2 4.8-2 6.8 0" />
          <polygon class="ed-accent-fill" points="54.5,42 57.5,42 56,44.2" />
          <!-- Perforated ticket -->
          <path class="ed-paper" d="M18 48h76v11a5.5 5.5 0 0 0 0 11v12H18V70a5.5 5.5 0 0 0 0-11V48Z" />
          <path class="ed-fine" stroke-dasharray="2.5 3" d="M67 49.5v31" />
          <!-- Vermilion wax seal / star stamp on left -->
          <circle class="ed-accent" cx="37" cy="65" r="9" stroke-width="1.5" />
          <path class="ed-accent-fill" d="M37 59.5l1.6 3.5 3.8.5-2.8 2.6.7 3.8L37 68l-3.3 1.9.7-3.8-2.8-2.6 3.8-.5 1.6-3.5Z" />
          <path class="ed-fine" d="M51 59h11M51 65h11M51 71h8M73 60h13M73 66h10M73 72h12" />
          <!-- Paws hooked over top edge -->
          <path class="ed-paper" d="M32 48c0-3.8 2.8-6 5.8-6s5.8 2.2 5.8 6H32ZM68.4 48c0-3.8 2.8-6 5.8-6s5.8 2.2 5.8 6H68.4Z" />
        </g>

        <!-- 7. wallet: cat leaning on stitched leather billfold with peeking vermilion-rimmed coin -->
        <g v-else-if="canonical === 'wallet'">
          <path class="ed-hatch" d="M16 86h80" />
          <!-- Peeking coin behind wallet -->
          <circle class="ed-paper" cx="81" cy="41" r="10.5" />
          <circle class="ed-accent" cx="81" cy="41" r="6.8" stroke-width="1.4" />
          <path class="ed-accent" stroke-width="1.5" d="M81 37v8M78.5 39.2c0-1.2 5-1.2 5 0s-5 1.6-5 3 5 1.4 5 0" />
          <!-- Cat head peeking left -->
          <path class="ed-paper" d="M29 36l-2.5-13 11.5 6.2c5-1.8 11-1.8 16 0L65.5 23 63 36c2.5 3.8 2.8 9 1 13H28c-1.8-4-1.5-9.2 1-13Z" />
          <circle class="ed-ink-fill" cx="39.5" cy="40.5" r="2" />
          <circle class="ed-ink-fill" cx="52.5" cy="40.5" r="2" />
          <polygon class="ed-accent-fill" points="44.5,44 47.5,44 46,46.2" />
          <path class="ed-fine" d="M26 42l-7-1M26 46l-7.5 1" />
          <!-- Stitched wallet body -->
          <rect class="ed-paper" x="20" y="49" width="68" height="34" rx="6" />
          <path class="ed-fine" stroke-dasharray="3 3" d="M25 54h58M25 78h58" />
          <!-- Clasp tab -->
          <path class="ed-paper" d="M68 60h22a4 4 0 0 1 4 4v4a4 4 0 0 1-4 4H68a6 6 0 0 1 0-12Z" />
          <circle class="ed-accent-fill" cx="72" cy="66" r="2.6" />
          <!-- Paws resting on wallet -->
          <path class="ed-paper" d="M31 49c0-3.5 2.8-5.5 5.6-5.5s5.6 2 5.6 5.5H31ZM50 49c0-3.5 2.8-5.5 5.6-5.5s5.6 2 5.6 5.5H50Z" />
        </g>

        <!-- 8. crown: regal aristocratic cat with fine crown and vermilion bow tie -->
        <g v-else-if="canonical === 'crown'">
          <path class="ed-hatch" d="M22 86h68" />
          <!-- Poised sitting body -->
          <path class="ed-paper" d="M35 84c-1-14 2.5-26 10-32h22c7.5 6 11 18 10 32H35Z" />
          <path class="ed-tail" d="M77 77c10-2 15-9 13-17-1.5-5.5-6-7-8.5-3.5" />
          <!-- Cat head -->
          <path class="ed-paper" d="M36 42l-3.5-14 13.5 7c6-2 14-2 20 0l13.5-7L76 42c3.2 4.5 3.8 11 .8 16C73 64 65 66 56 66s-17-2-20.8-8c-3-5-2.4-11.5.8-16Z" />
          <!-- Crown perched cleanly on head -->
          <path class="ed-paper" d="M43 30l-3-13 9 7 7-10 7 10 9-7-3 13H43Z" />
          <circle class="ed-accent-fill" cx="56" cy="24.5" r="2.2" />
          <circle class="ed-ink-fill" cx="47.5" cy="48" r="2" />
          <circle class="ed-ink-fill" cx="64.5" cy="48" r="2" />
          <polygon class="ed-accent-fill" points="54.5,52 57.5,52 56,54.2" />
          <path class="ed-fine" d="M56 54.2v2c-1.8 1.8-4.5 1.4-5.4-.2M56 56.2c1.8 1.8 4.5 1.4 5.4-.2" />
          <path class="ed-fine" d="M33 50l-8-1M33 54l-8.5 1M79 50l8-1M79 54l8.5 1" />
          <!-- Vermilion bow tie -->
          <path class="ed-accent-fill" d="M56 66l-9-4.5v9L56 66Zm0 0 9-4.5v9L56 66Z" />
          <circle class="ed-paper" cx="56" cy="66" r="2.3" />
          <!-- Sparkles -->
          <path class="ed-accent" stroke-width="1.3" d="M23 24v6M20 27h6M89 22v6M86 25h6" />
        </g>

        <!-- 9. portrait: artist cat in vermilion beret framed inside a gallery polaroid with brush -->
        <g v-else-if="canonical === 'portrait'">
          <path class="ed-hatch" d="M22 87h68" />
          <!-- Tilted gallery frame -->
          <rect class="ed-paper" x="26" y="18" width="54" height="64" rx="4" />
          <rect class="ed-screen" x="32" y="24" width="42" height="44" rx="2" />
          <path class="ed-fine" d="M36 75h24" />
          <!-- Cat bust inside frame -->
          <path class="ed-paper" d="M40 68c0-7 3.5-12 8.5-14h9c5 2 8.5 7 8.5 14H40Z" />
          <path class="ed-paper" d="M40 43l-2-10 9.5 4.8c3.8-1.4 7.2-1.4 11 0L68 33l-2 10c2 3.2 2.4 7.8.5 11.2-2.2 3.8-6.8 5.8-13.5 5.8s-11.3-2-13.5-5.8c-1.9-3.4-1.5-8 .5-11.2Z" />
          <!-- Vermilion artist beret -->
          <path class="ed-accent-fill" d="M39 36c2-7.5 13-10.5 23-7.5 5 1.5 7 5 5.5 7.8-6-2.5-19-2.8-28.5-.3Z" />
          <path class="ed-accent" stroke-width="1.6" d="M55 27.5l2-3.2" />
          <circle class="ed-ink-fill" cx="47.5" cy="47" r="1.8" />
          <circle class="ed-ink-fill" cx="58.5" cy="47" r="1.8" />
          <polygon class="ed-accent-fill" points="51.8,50.5 54.2,50.5 53,52.3" />
          <path class="ed-fine" d="M50 54.5c1.8 1.2 4.2 1.2 6 0" />
          <!-- Paintbrush resting diagonally on right -->
          <path d="M77 77L91 41" stroke-width="2" />
          <path class="ed-accent-fill" d="M91 41c1.5-5 5-8 6.5-6.5s-1 6-6.5 6.5Z" />
        </g>

        <!-- 10. chat: attentive cat waving beside a clean editorial speech bubble -->
        <g v-else-if="canonical === 'chat'">
          <path class="ed-hatch" d="M16 86h80" />
          <!-- Cat on left -->
          <path class="ed-paper" d="M20 84c0-14 3.5-26 10.5-31h18c7 5 10.5 17 10.5 31H20Z" />
          <path class="ed-paper" d="M22 39l-2.5-13.5 12 6.5c5.2-1.8 11.2-1.8 16.5 0l12-6.5L57.5 39c2.8 4.2 3.2 10 .8 14.8C55 59.5 48.2 61.5 39.8 61.5S24.5 59.5 21.2 53.8c-2.4-4.8-2-10.6.8-14.8Z" />
          <path class="ed-ink-line" d="M29.5 45.5c1.8-2 4.4-2 6.2 0M43.8 45.5c1.8-2 4.4-2 6.2 0" />
          <polygon class="ed-accent-fill" points="38.3,49 41.3,49 39.8,51.2" />
          <path class="ed-fine" d="M39.8 51.2v2c-1.5 1.7-4 1.3-4.8-.2M39.8 53.2c1.5 1.7 4 1.3 4.8-.2" />
          <path class="ed-fine" d="M19 47l-7-1M19 51l-7.5 1" />
          <!-- Raised waving paw -->
          <path class="ed-paper" d="M56 64c4-4 8-9 10-8 2.5 1.2 2 5.5-1 8.5l-7 5.5" />
          <!-- Speech bubble on upper right -->
          <path class="ed-paper" d="M64 20h29a5 5 0 0 1 5 5v18a5 5 0 0 1-5 5H74l-8 7 1.5-7H64a5 5 0 0 1-5-5V25a5 5 0 0 1 5-5Z" />
          <circle class="ed-accent-fill" cx="71" cy="34" r="2.2" />
          <circle class="ed-ink-fill" cx="78.5" cy="34" r="2.2" />
          <circle class="ed-ink-fill" cx="86" cy="34" r="2.2" />
        </g>

        <!-- 11. geek: developer cat with rectangular glasses behind open laptop showing </> -->
        <g v-else>
          <path class="ed-hatch" d="M14 86h84" />
          <!-- Cat head behind laptop -->
          <path class="ed-paper" d="M37 33l-3-14 13 6.8c5.8-2 12.2-2 18 0l13-6.8-3 14c3 4 3.5 9.5 1.5 14H35.5c-2-4.5-1.5-10 1.5-14Z" />
          <path class="ed-fine" d="M38 29l-1-6 5.5 3M74 29l1-6-5.5 3" />
          <!-- Rectangular geek frames -->
          <rect class="ed-paper" x="41" y="34" width="12" height="9" rx="2" stroke-width="1.5" />
          <rect class="ed-paper" x="59" y="34" width="12" height="9" rx="2" stroke-width="1.5" />
          <path d="M53 38.5h6" stroke-width="1.5" />
          <circle class="ed-ink-fill" cx="47" cy="38.5" r="1.7" />
          <circle class="ed-ink-fill" cx="65" cy="38.5" r="1.7" />
          <polygon class="ed-accent-fill" points="54.5,44 57.5,44 56,46" />
          <!-- Open laptop -->
          <rect class="ed-paper" x="23" y="48" width="66" height="31" rx="4" />
          <rect class="ed-screen" x="28" y="52.5" width="56" height="22" rx="2" />
          <path class="ed-accent" stroke-width="1.9" d="M47 59.5l-5 4 5 4M65 59.5l5 4-5 4M58.5 58l-5 11" />
          <path class="ed-paper" d="M16 79h80l-3 5H19l-3-5Z" />
          <!-- Paws peeking on lid -->
          <path class="ed-paper" d="M30 48c0-3.2 2.6-5.2 5.4-5.2s5.4 2 5.4 5.2H30ZM71.2 48c0-3.2 2.6-5.2 5.4-5.2s5.4 2 5.4 5.2H71.2Z" />
        </g>
      </g>
    </g>
  </svg>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { vStudioGreeting } from '@/utils/studioGreeting'
import type { KittyMascotVariant } from '@/components/common/KittyMascotSvg.vue'
import { normalizeMascotVariant } from '@/features/mascot/mascotStyle'

const props = withDefaults(defineProps<{
  variant?: KittyMascotVariant
  size?: number | string
}>(), { variant: 'coffee' })

const canonical = computed(() => normalizeMascotVariant(props.variant))

const svgStyle = computed(() => {
  if (!props.size) return undefined
  return { width: typeof props.size === 'number' ? `${props.size}px` : props.size, height: 'auto', flexShrink: '0' }
})
</script>

<style>
.kitty-mascot--editorial {
  display: block;
  overflow: visible;
  color: #1f1e1a;
  --ed-paper: #faf8f2;
  --ed-screen: #efeade;
  --ed-accent: #c85420;
  --ed-hatch: rgba(31, 30, 26, 0.28);
  --ed-hatch-fill: rgba(31, 30, 26, 0.14);
}
html.dark .kitty-mascot--editorial,
body.dark .kitty-mascot--editorial,
.dark .kitty-mascot--editorial,
[data-theme='dark'] .kitty-mascot--editorial {
  color: #ece8dc;
  --ed-paper: #22241f;
  --ed-screen: #2f322a;
  --ed-accent: #e67e46;
  --ed-hatch: rgba(236, 232, 220, 0.30);
  --ed-hatch-fill: rgba(236, 232, 220, 0.16);
}
.kitty-mascot--editorial .ed-paper { fill: var(--ed-paper); }
.kitty-mascot--editorial .ed-screen { fill: var(--ed-screen); }
.kitty-mascot--editorial .ed-fine { stroke-width: 1.2; fill: none; }
.kitty-mascot--editorial .ed-ink-line { fill: none; stroke-width: 1.8; }
.kitty-mascot--editorial .ed-ink-fill { fill: currentColor; stroke: none; }
.kitty-mascot--editorial .ed-tail { fill: none; stroke-width: 2; }
.kitty-mascot--editorial .ed-accent { stroke: var(--ed-accent); fill: none; }
.kitty-mascot--editorial .ed-accent-fill { fill: var(--ed-accent); stroke: none; }
.kitty-mascot--editorial .ed-hatch { stroke: var(--ed-hatch); stroke-width: 1.15; fill: none; }
.kitty-mascot--editorial .ed-hatch-fill { fill: var(--ed-hatch-fill); stroke: currentColor; stroke-width: 1.25; }
.kitty-mascot--editorial .dream-z { stroke: var(--ed-accent); stroke-width: 1.45; fill: none; animation: ed-dream-rise 4.8s ease-in-out infinite; }
.kitty-mascot--editorial .dream-z--mid { animation-delay: -1.6s; }
.kitty-mascot--editorial .dream-z--far { animation-delay: -3.2s; }

@keyframes ed-dream-rise {
  0%, 100% { transform: translate(-2px, 5px); opacity: 0; }
  25% { opacity: 0.95; }
  75% { opacity: 0.65; }
  94% { transform: translate(3px, -5px); opacity: 0; }
}

@media (prefers-reduced-motion: reduce) {
  .kitty-mascot--editorial .dream-z { animation: none; }
  .kitty-mascot--editorial .dream-z--mid { opacity: 0.75; }
  .kitty-mascot--editorial .dream-z--far { opacity: 0.5; }
}
</style>
