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
    signedIn: '给力 API · 旧站已登录',
    title: '确认迁移额度',
    changed: '该申请已失效、余额发生变化或账户暂时无法迁移。请从新站重新发起。已迁移的余额不会重复入账，如有疑问请联系站长。',
    back: '返回控制台',
    amount: '旧站账面余额',
    affRewards: '随迁邀请返利（含待解冻，转入新站邀请余额）',
    destination: '转入新站',
    create: '用当前邮箱开户',
    after: '新站余额',
    notice: '按 1∶1 转入。请确认接收账号属于你。迁移后旧站密钥停用，请在新站创建新的 API Key。',
    debt: '负余额也会一并转入，后续充值自动抵扣。',
    cancel: '取消',
    confirm: '确认迁移',
    loading: '正在核对余额…',
    oldSite: '旧站',
    newSite: '新站',
    stepStart: '开始',
    stepVerify: '确认',
    stepDone: '完成',
    redirecting: '正在确认并安全返回新站…',
    bannerAriaLabel: 'GeiliAPI 新站余额迁移活动通知',
    bannerBadge: '新站迁移活动',
    bannerPrefix: 'GeiliAPI 全新主站',
    bannerSuffix: '现已上线 · 旧站余额 1∶1 一键无损迁移，新户迁移立享专属活动赠金',
    bannerCompact: '新站 geiliapi.com 上线 · 余额 1∶1 一键迁移享专属赠金',
    bannerCta: '立即前往迁移',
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
