import upstream from './upstream'
import providerImport from './providerImport'
import operations from './operations'
import moderationUsers from './moderationUsers'
import groupCacheTest from './groupCacheTest'
import overview from './overview'
import channels from './channels'
import accounts from './accounts'
import resources from './resources'
import ops from './ops'
import settings from './settings'
import audit from './audit'
import plugins from './plugins'
import promptAudit from './promptAudit'
import safetyPromptAudit from './safetyPromptAudit'
import riskControl from './riskControl'
import riskDistill from './riskDistill'
import jevModeration from './jevModeration'

export default {
  ...upstream,
  ...providerImport,
  ...operations,
  ...moderationUsers,
  ...groupCacheTest,
  ...overview,
  ...channels,
  ...accounts,
  ...resources,
  ...ops,
  ...settings,
  ...audit,
  ...plugins,
  ...promptAudit,
  ...safetyPromptAudit,
  riskControl: {
    ...channels.riskControl,
    ...riskControl.riskControl,
  },
  ...riskDistill,
  ...jevModeration,
}
