### NEW RESOURCES

- `pingone_risk_settings`

### ENHANCEMENTS

- `resource/pingone_risk_policy`: `policy_weights` and `policy_scores` are now individually optional and mutually exclusive, allowing mitigation-only policy set configurations (for example, for MFA-only licenses or the environment's default fallback policy) without triggering license errors on aggregated-score evaluations.

### NOTES

- bump `go.opentelemetry.io/otel/sdk` v1.45.0 => v1.47.0
- bump `github.com/hashicorp/terraform-plugin-sdk/v2` v2.40.1 => v2.41.1
- bump `github.com/pingidentity/pingone-go-sdk-legacy/management` v0.84.0 => v0.86.0
- Update Connector Reference Guide (01 December 2026).

