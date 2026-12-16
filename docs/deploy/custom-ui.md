# Personal appearance files

Open **「Settings → Personalization → Standard forum appearance (JSON)」** to copy an AI prompt, view the configuration guide, upload a file, or paste JSON. Saving applies the appearance to the signed-in account and loads it on that account's other devices. Mobile layout keeps the available screen width. The interface is light only; `accentDark` is still accepted and stored but has no effect in the standard frontend.

## Appearance example

**「Warm paper」** uses paper-toned cards. Choose **「Load appearance example」** to place the JSON in the editor. Edit any values and choose **「Save and apply appearance」**. The example is available for copying and downloading in the same dialog. [「Warm paper」 JSON](../../web/src/assets/ui-examples/paper-appearance.json)

## Configuration format

Use UTF-8 JSON up to 4 KB. `version` is required. Omit any other field to use the site default. The server validates the structure before saving it.

| Field | Accepted values |
| --- | --- |
| `accentLight`, `accentDark` | Six-digit hex colors |
| `surfaceStyle` | `paper` |
| `contentWidth` | `narrow` (1080 px), `standard` (1440 px, default), `wide` (1760 px) |
| `density` | `compact`, `comfortable` |
| `radius` | `sharp` (square, default), `soft`, `rounded` |

Enable **「Let people copy the configuration from my public profile」** to show a copy button on the profile. Other users can paste the copied configuration into their own appearance settings. Restoring default appearance also removes its public copy button.

Apply database migration `0046_user_ui_preferences` before deploying this feature.
