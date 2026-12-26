# Community framework development baseline

The [October 2026 verification](community-verification.md) covers the first five phases. The table pairs the original goals with current operating instructions.

| Phase | Original scope | Current guide |
| --- | --- | --- |
| 1 | Identity groups, explicit permissions, independent operators, immediate revocation and audit logs | [Group administration](starisle.md#group-administration) |
| 2 | Optional courses, nested categories, lessons, attachments and moderated Q&A | [Course configuration](deploy/configuration.md#optional-product-modules-courses-projects) · [Course media](starisle.md#existing-course-media) |
| 3 | Random review assignment, configurable 48-hour deadline, reassignment and missed-review accounting | [Manual review](starisle.md#manual-review) · [Moderation modes](deploy/ai-moderation.md) |
| 4 | Email or phone verification with one-time codes | [Contact verification](deploy/configuration.md#contact-verification-account_verify) |
| 5 | Upload limits, client video compression, file validation and storage in AliOSS or LocalOSS | [Upload limits](deploy/configuration.md#upload-limits-uploads) · [Object storage](deploy/object-storage.md) |
| Course UX follow-up | Category directory, direct lesson navigation, dedicated watch page and separate teaching controls | [Enrollment and progress](starisle.md#enrollment-and-progress) |

## Original defaults

The original design assigned Guest to unverified accounts and Member after contact verification. Administrators managed groups and permissions in the backend UI and had no default review exemption. Visitors could browse public posts and the course catalog. Members could view lessons, publish, upload and initiate messages. See the [current messaging rules](starisle.md#private-messages) for restrictions on who can contact whom.

The server provisioned operators separately from group membership and enforced ownership and visibility checks. Course questions and replies required review. Course uploads were exempt.

For schema changes, follow the [PostgreSQL migration guide](deploy/database.md#running-migrations) and verify that existing data survives the upgrade.
