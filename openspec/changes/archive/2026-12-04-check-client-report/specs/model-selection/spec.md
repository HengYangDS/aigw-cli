## REMOVED Requirements

### Requirement: A client-depth check runs the client privately

**Reason**: It moves to `client-verification`, whose purpose is how a real client session proves a model at the
client depth of `aigw check`; with this Change's additions it would have grown `model-selection` past the repository's
specification size limit.

**Migration**: `client-verification` holds it under the same title, with every scenario and this Change's additions.
