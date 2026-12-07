### NEW RESOURCES

[ae7efd23](https://github.com/pingidentity/terraform-provider-pingone/commit/ae7efd23) `pingone_risk_settings` [#1432](https://github.com/pingidentity/terraform-provider-pingone/pull/1432)

### ENHANCEMENTS

[2009d54a](https://github.com/pingidentity/terraform-provider-pingone/commit/2009d54a) `resource/pingone_risk_policy`: `policy_weights` and `policy_scores` are now individually optional and mutually exclusive, allowing mitigation-only policy set configurations (for example, for MFA-only licenses or the environment's default fallback policy) without triggering license errors on aggregated-score evaluations. [#1445](https://github.com/pingidentity/terraform-provider-pingone/pull/1445)

### NOTES

[92578b34](https://github.com/pingidentity/terraform-provider-pingone/commit/92578b34) bump `go.opentelemetry.io/otel/sdk` v1.45.0 => v1.47.0 [#1435](https://github.com/pingidentity/terraform-provider-pingone/pull/1435)
[64b1f26b](https://github.com/pingidentity/terraform-provider-pingone/commit/64b1f26b) bump `github.com/hashicorp/terraform-plugin-sdk/v2` v2.40.1 => v2.41.1 [#1446](https://github.com/pingidentity/terraform-provider-pingone/pull/1446)
[3388ae86](https://github.com/pingidentity/terraform-provider-pingone/commit/3388ae86) bump `github.com/pingidentity/pingone-go-sdk-legacy/management` v0.84.0 => v0.86.0 [#1450](https://github.com/pingidentity/terraform-provider-pingone/pull/1450)
[966cb06d](https://github.com/pingidentity/terraform-provider-pingone/commit/966cb06d) Update Connector Reference Guide (01 December 2026). [#1454](https://github.com/pingidentity/terraform-provider-pingone/pull/1454)

