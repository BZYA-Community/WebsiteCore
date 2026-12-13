# Automatic moderation

Configure `ai_moderation` in the server's `config.yaml`. Development and production use the same configuration and review pipeline.

```yaml
ai_moderation:
  enabled: true
  api_url: https://api.openai.com/v1/chat/completions
  api_key: ""
  api_key_env: WEBSITECORE_AI_MODERATION_KEY
  api_key_file: custom/ai-moderation.secret
  models: [gpt-5.4-mini]
```

`api_key_file` reads a private one-line text file relative to the service working directory. If the file option is empty, the server can read the key from `api_key` or the named environment variable. Use the full OpenAI-compatible Chat Completions URL. Every configured model must accept text and inline images and support `response_format: {type: json_object}`. If a request or verdict fails, the service tries the next configured model. HTTPS is required for remote providers. Loopback HTTP is supported for local provider stubs.

The forum rejects text that contains only whitespace or invisible characters on text-required submissions. It also rejects explicit Unicode bidirectional controls in user submissions. Ordinary right-to-left scripts and emoji remain valid. These input checks run independently of the AI review setting. [Unicode bidirectional algorithm](https://www.unicode.org/reports/tr9/)

## Apply the database migration

Run the new build's `migrate` command with the production configuration before starting the new service. This applies migration 0047, which adds the persistent worker lease and retry state. Run migrations again after changing `ai_moderation.enabled`, even if the schema is already at version 0047. Migration and application startup both reconcile reviewer assignments when automatic moderation is enabled. Existing installations can keep their tables and data.

On activation, the built-in reviewer group and custom groups whose only grant is `content.review` lose their memberships. Affected accounts fall back to their ordinary automatic group and retain unrelated memberships. Manual review permission is suppressed for all accounts, including operators. Existing pending tasks move to the automatic queue. Administrators with audit viewing access can still inspect the queue and the audit history. If you turn automatic moderation off, review the grants in any mixed-purpose groups and reassign the dedicated reviewer memberships needed for manual moderation. Audit history is retained.

## What happens at submission

The server screens text against the bundled open [English and Chinese word lists](../../internal/moderation/wordlists/README.md) as part of the submission transaction. It normalizes Unicode, applies English word boundaries, and skips single-character Chinese entries to reduce incidental matches. A match rejects the submission immediately and returns an error to the browser. The matched term is kept out of responses and logs.

Content that passes screening is saved as pending. The automatic worker reviews non-private posts and linked GitHub or Codeberg project submissions, comments and replies, course questions and answers, article and collection submissions and comments, nicknames, and uploaded avatars. Private posts and their comments are excluded. The worker sends the evidence needed for assessment to the configured model provider. GitHub-synced avatars and dynamic content fetched from linked repositories follow their integration policies.

In the automatic workflow, upload still PNG, JPEG or WebP images to site storage. Up to eight images can be reviewed in one task, with up to 5 MiB per image and 15 MiB total. Review checks approved storage references without fetching arbitrary external image addresses. Video, audio, generic attachments and embedded Markdown media are rejected as unsupported in the automatic workflow. Regular web links stay available. The image host reviews the uploaded image before issuing its public URL.

Timeouts, malformed model responses and uncertain judgments leave content pending, with retries and no publication. Confirm model access and image support in the target environment before switching reviewer assignment off. Model decisions are stored with the review task and audit history using the automatic actor ID `0`. Rejected content receives the existing review result notification where the content type supports it.
