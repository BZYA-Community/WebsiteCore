# Personal frontend bundles

Open **「Settings → Personalization → Custom frontend」** to upload the compiled files for a personal version of Starisle. The dialog also has a copyable AI prompt and the official example. Preview the result before turning on **「Open as my home page」**. The default applies when you are signed in to that account. The host toolbar provides links to settings and the standard forum home.

The [AI authoring brief](custom-frontend-ai.md) documents the decisions and deliverables that the settings prompt asks your coding assistant to handle.

The official **「崩铁」** example puts recent posts and open-source projects from GitHub and Codeberg together on a single page. The navigation includes courses and columns when the site enables access to them. Open a post or project for a reading view or continue to the standard forum for interactions. [Download the example ZIP](../../web/src/assets/ui-examples/bengtie.zip)

## Build and package a frontend

Build your frontend for static hosting. For a Vite build, set `base: './'`. Use hash routes such as `#posts/12` for navigation inside the bundle. Include the compiled HTML, JavaScript, styles, and any self-hosted assets. Put `index.html` at the ZIP root and use relative asset URLs, including in CSS.

```text
index.html
assets/app.js
assets/app.css
assets/banner.webp
```

The ZIP can contain up to 256 files, with an upload limit of 12 MiB, an expanded limit of 32 MiB, and a per-file limit of 8 MiB. Package contents may include HTML, JavaScript, CSS, JSON, text, and supported web images, fonts, audio or video. Keep credentials and private data out of the package.

If you are modifying the official example in this repository, edit the files in [web/examples/bengtie](../../web/examples/bengtie) and run `python web/scripts/package-bengtie.py` from the repository root. Run it with `--check` to verify that the example ZIP matches the source files.

## Read public forum data

The bundle runs inside a script-enabled sandbox with an opaque origin. The host supplies a small read-only bridge with public data. Account tokens, private posts, and other signed-in data are outside this bridge. Use local bundle assets for styling, and route interactions such as composing, messaging, or changing settings to the standard forum. Network requests, workers, embedded frames and form submissions are disabled inside the bundle.

Send requests to `window.parent` using `postMessage` with a string `id` of 1–64 characters. Match each response to that ID and check that `event.source === window.parent`.

```js
window.addEventListener('message', (event) => {
  if (event.source !== window.parent) return;
  const reply = event.data;
  if (reply?.type !== 'websitecore:response' || reply.id !== 'posts-1') return;
  if (!reply.error) renderPosts(reply.data.items);
});

window.parent.postMessage({
  type: 'websitecore:request',
  id: 'posts-1',
  action: 'posts',
  params: { page: 1, limit: 8 },
}, '*');
```

| Read action | Parameters | Data on success |
| --- | --- | --- |
| `sections` | None | `posts`, `projects`, `courses` and `columns` booleans, plus `locale` and `theme` |
| `posts`, `projects`, `courses`, `columns` | Optional `page`, `limit` and `keyword` | An object with `items`, `page` and `total` |
| `post`, `project`, `course`, `column` | Positive numeric `id` | A public item with a longer summary when available |

Items have `id`, `title`, `summary`, `author` and `created_on`. Counts such as `likes` and `comments` are optional. `created_on` is Unix time in seconds. Render `title`, `summary` and `author` as text, for example with `textContent`. A failure response contains `error`. Handle empty lists and failures so the user can continue browsing or switch to the standard forum.

To open a standard page, send `websitecore:navigate` with the target `page` and an optional `params` object. For a detail page pass a positive numeric ID.

```js
window.parent.postMessage({
  type: 'websitecore:navigate',
  page: 'project',
  params: { id: 42 },
}, '*');
```

Available targets include `home`, `projects`, `post`, `project`, `courses`, `course`, `columns`, `column`, `topic`, `compose-md`, `image-host`, `messages`, `profile`, `collection`, `following` and `setting`. The host still applies its usual login and permissions for those pages. `home` opens the standard home, even when the bundle is the account's default.

## Deploy the feature

Apply database migration `0048_user_ui_bundle` with the new build before starting the service. The bundle files and per-account preference are stored in PostgreSQL. When a reverse proxy limits request bodies, allow a 12 MiB upload on `PUT /v1/user/ui-bundle`. Accounts can replace or delete their bundle through settings. Replacement and deletion invalidate its previous asset URL.

Deploy the standard frontend and API on the same origin by default. For a split deployment, add the exact standard frontend origin to `WebServer.message_stream_origins` in `config.yaml`. Include the scheme and any non-default port. The asset response uses that list in its `frame-ancestors` policy. Preserve the API's CSP and CORS headers through the reverse proxy.

Authenticated management uses `GET`, `PUT` and `DELETE` at `/v1/user/ui-bundle`, with a raw `application/zip` body for upload. Change the default-home preference with `PUT /v1/user/ui-bundle/preference` and a JSON `default_home` boolean. Bundle files are retrieved through `GET` and `HEAD` at `/v1/ui-bundle/:id/*asset`. Treat the opaque bundle ID as a private link and keep it out of logs and shared screenshots.
