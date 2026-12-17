import adminAccessKeys from './adminAccessKeys'
import mcp from './mcp'
import landing from './landing'
import common from './common'
import dashboard from './dashboard'
import channelMonitorV2 from './channelMonitorV2'
import batchImage from './batchImage'
import admin from './admin'
import misc from './misc'

import subscriptionRights from './subscriptionRights'

import responseAudit from './responseAudit'
import supplier from './supplier'
import invoice from './invoice'
import gptIq from './gptIq'

export default {
  walletMove: {
    signedIn: 'Geili API · Signed in',
    title: 'Confirm balance transfer',
    changed: 'The request expired, the balance changed or this account cannot be transferred. Restart on the new site or contact the operator. Completed transfers are never credited twice.',
    back: 'Back to dashboard',
    amount: 'Old balance',
    affRewards: 'Referral rewards included (available + pending thaw)',
    destination: 'Receiving account',
    create: 'Create with current email',
    after: 'New balance',
    notice: 'Transfer at 1:1. Confirm you own the destination. Old keys will stop working. Create a new API key on the new site.',
    debt: 'Negative balances carry over and are offset by top-ups.',
    cancel: 'Cancel',
    confirm: 'Confirm transfer',
    loading: 'Checking your balance…',
    oldSite: 'Old site',
    newSite: 'New site',
    stepStart: 'Start',
    stepVerify: 'Verify',
    stepDone: 'Done',
    redirecting: 'Confirming and returning safely to the new site…',
    bannerAriaLabel: 'GeiliAPI new site balance migration event notice',
    bannerBadge: 'Migration Event',
    bannerPrefix: 'GeiliAPI has upgraded to',
    bannerSuffix: '· Transfer your balance 1:1 seamlessly with exclusive new-account migration bonus',
    bannerCompact: 'geiliapi.com is live · Transfer balance 1:1 + migration bonus',
    bannerCta: 'Migrate Now',
  },
  ...responseAudit,
  ...supplier,
  ...invoice,
  ...gptIq,
  ...subscriptionRights,
  adminAccessKeys,
  mcp,
  ...landing,
  ...common,
  ...dashboard,
  ...channelMonitorV2,
  ...batchImage,
  admin,
  ...misc,
}
