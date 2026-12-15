# Personal appearance files

If you want to design your own pages and navigation, follow the guide to [uploading a compiled frontend](custom-frontend.md).

Open **「Settings → Personalization → Standard forum appearance (JSON)」** to copy an AI prompt, view the configuration guide, upload a file, or paste JSON. Saving applies the appearance to the signed-in account and loads it on that account's other devices. Mobile layout keeps the available screen width. Dark and light modes follow the operating system.

## Appearance example

**「Warm paper」** uses paper-toned cards in light mode and warm graphite in dark mode. Choose **「Load appearance example」** to place the JSON in the editor. Edit any values and choose **「Save and apply appearance」**. The example is available for copying and downloading in the same dialog. [「Warm paper」 JSON](../../web/src/assets/ui-examples/paper-appearance.json)

## Configuration format

Use UTF-8 JSON up to 4 KB. `version` is required. Omit any other field to use the site default. The server validates the structure before saving it.

| Field | Accepted values |
| --- | --- |
| `accentLight`, `accentDark` | Six-digit hex colors |
| `surfaceStyle` | `paper` |
| `contentWidth` | `narrow`, `standard`, `wide` |
| `density` | `compact`, `comfortable` |
| `radius` | `sharp`, `soft`, `rounded` |

Enable **「Let people copy the configuration from my public profile」** to show a copy button on the profile. Other users can paste the copied configuration into their own appearance settings. Restoring default appearance also removes its public copy button.

Apply database migration `0046_user_ui_preferences` before deploying this feature.

## Compiled personal frontends

Open **「Settings → Personalization → Custom frontend」** to upload a ZIP with your built site. Place `index.html` at the archive root and use relative paths for scripts, styles, fonts, and images. When using Vite, configure `base: './'` before building and ZIP the contents of the output folder. The limits are 12 MiB compressed, 32 MiB expanded, 8 MiB per file, and 256 files. [「崩铁」ZIP example](../../web/src/assets/ui-examples/bengtie.zip)

Choose **「Open frontend」** to preview the bundle. Turn on **「Open as my home page」** to open it when you visit the forum home page. The native toolbar always offers **「Back to the forum」** and **「Manage frontend」**. You can also open `/#/?native=1` to reach the forum home page directly. Replacing a bundle keeps your homepage preference. Removing it restores the forum home page.

Your bundle runs in an isolated frame. Use bundled assets for its interface and the forum's public-read bridge for supported forum data and native navigation.
