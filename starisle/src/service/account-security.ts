// Use WebsiteCore's WebAuthn implementation through the same transport as
// the rest of this client. The host application's HTTP adapter is build-specific.
import { shallowRef } from 'vue';
import { PasskeyBrowserError } from '@websitecore/account-security';
import { t } from '../locales';

export {
  supportsPasskeys,
  securityStatus,
  startTOTP,
  finishTOTP,
  disableTOTP,
  type TOTPSetup,
  addPasskey,
  removePasskey,
  renamePasskey,
  startPasskeyLogin,
  loginWithPasskey,
  finishTwoFactor,
  type LoginResult,
  type Passkey,
  type SecurityStatus,
} from '@websitecore/account-security';

// Enrollment invalidates the session before the user can save these.
// Hand off to the sign-in screen in memory only; never put codes in a URL or storage.
export const newRecoveryCodes = shallowRef<string[]>([]);

export function passkeyProblem(error: unknown): string | undefined {
  if (!(error instanceof PasskeyBrowserError)) return;
  if (error.name === 'NotAllowedError' || error.name === 'AbortError')
    return t('auth.passkeyVerificationCancelledRetryOrUsePassword');
  if (error.name === 'InvalidStateError')
    return t('auth.thisPasskeyIsAlreadyRegistered');
  if (error.name === 'SecurityError' || error.name === 'NotSupportedError')
    return t('auth.useSystemBrowserThatSupportsPasskeysSite');
  return t('auth.passkeyVerificationFailedPleaseTryAgain');
}
