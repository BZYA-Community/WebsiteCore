// Use WebsiteCore's WebAuthn implementation through the same transport as
// the rest of this client. The host application's HTTP adapter is build-specific.
import { PasskeyBrowserError } from '@websitecore/account-security'
import { t } from '../state'

export {
  supportsPasskeys,
  securityStatus,
  addPasskey,
  removePasskey,
  startPasskeyLogin,
  loginWithPasskey,
  finishTwoFactor,
  type LoginResult,
  type Passkey,
  type SecurityStatus,
} from '@websitecore/account-security'

export function passkeyProblem(error: unknown): string | undefined {
  if (!(error instanceof PasskeyBrowserError)) return
  if (error.name === 'NotAllowedError' || error.name === 'AbortError')
    return t(
      '未完成通行密钥验证。可重试或使用密码登录。',
      'Passkey verification cancelled. Retry or use a password.',
    )
  if (error.name === 'InvalidStateError')
    return t('这台设备的通行密钥已经添加过了。', 'This passkey is already registered.')
  if (error.name === 'SecurityError' || error.name === 'NotSupportedError')
    return t(
      '当前浏览器无法使用此通行密钥，请在系统浏览器打开本站。',
      'Use a system browser that supports passkeys for this site.',
    )
  return t('通行密钥验证失败，请重试。', 'Passkey verification failed. Please try again.')
}
