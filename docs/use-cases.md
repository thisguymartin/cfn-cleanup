# Use Cases

Example workflows and commands for common scenarios with `cfn-cleanup`.

---

## 1. Feature branch / dev stack cleanup

**Scenario:** Your team names stacks like `myapp-feat-123-foo` or `myapp-dev-alice`. Merged PRs and abandoned branches leave stacks running and costing money.

**Workflow:**

1. **See what’s out there (no changes):**
   ```bash
   cfn-cleanup -prefix="myapp-feat"
   ```

2. **Limit to stacks older than 7 days:**
   ```bash
   cfn-cleanup -prefix="myapp-feat" -max-age=7
   ```

3. **Preview what would be deleted (respects protection tags):**
   ```bash
   cfn-cleanup -prefix="myapp-feat" -max-age=7 -dry-run
   ```

4. **Delete with confirmation:**
   ```bash
   cfn-cleanup -prefix="myapp-feat" -max-age=7 -delete
   ```

**Tip:** Use a consistent prefix in your stack-naming (e.g. `myapp-feat-`, `myapp-dev-`) so one prefix covers all ephemeral stacks.

---

## 2. CI/CD scheduled cleanup

**Scenario:** CI creates stacks per commit or PR (e.g. `ci-myapp-pr-456`). You want a nightly job to remove stacks older than 3 days, with no prompts.

**Workflow:**

- Run in CI with `-delete -force` and a short `-max-age`:
  ```bash
  cfn-cleanup -prefix="ci-myapp-pr" -max-age=3 -delete -force
  ```

- Optionally increase concurrency to finish faster:
  ```bash
  cfn-cleanup -prefix="ci-myapp-pr" -max-age=3 -delete -force -concurrency=5
  ```

- Use the correct AWS credentials (env vars, OIDC, or profile):
  ```bash
  cfn-cleanup -prefix="ci-myapp-pr" -max-age=3 -delete -force -profile=ci-cleanup-role
  ```

**Tip:** Tag any long-lived or “golden” CI stacks with `cfn-cleanup:protected=true` so the job never deletes them.

---

## 3. Staging / PR preview environments

**Scenario:** Each PR gets a stack like `staging-myapp-pr-789`. After merge, those stacks should be torn down, but you want to avoid deleting anything still in use.

**Workflow:**

1. **List and preview by prefix:**
   ```bash
   cfn-cleanup -prefix="staging-myapp-pr" -dry-run
   ```

2. **Only target stacks older than 14 days:**
   ```bash
   cfn-cleanup -prefix="staging-myapp-pr" -max-age=14 -dry-run
   ```

3. **Delete after reviewing the dry-run output:**
   ```bash
   cfn-cleanup -prefix="staging-myapp-pr" -max-age=14 -delete
   ```

**Tip:** If a specific PR env must stay up (e.g. for a demo), tag that stack:
  ```bash
  aws cloudformation update-stack --stack-name staging-myapp-pr-789 --use-previous-template \
    --tags Key=cfn-cleanup:protected,Value=true
  ```

---

## 4. Cost optimization / bill reduction

**Scenario:** You want to regularly trim old dev/test stacks to control cost, without touching production.

**Workflow:**

1. **Audit by prefix (e.g. non-prod):**
   ```bash
   cfn-cleanup -prefix="dev-"   # or "test-", "sandbox-", etc.
   cfn-cleanup -prefix="dev-" -max-age=30
   ```

2. **Dry-run before any delete:**
   ```bash
   cfn-cleanup -prefix="dev-" -max-age=30 -dry-run
   ```

3. **Delete in a specific region:**
   ```bash
   cfn-cleanup -prefix="dev-" -max-age=30 -region=us-east-1 -delete
   ```

**Tip:** Use different prefixes (or multiple runs) for dev vs test vs sandbox so you can tune `-max-age` per environment.

---

## 5. Multi-account or multi-profile cleanup

**Scenario:** You have dev/staging/prod AWS accounts or profiles and want to clean only dev/staging.

**Workflow:**

- **Dev account (profile):**
  ```bash
  cfn-cleanup -prefix="myapp-" -profile=dev-account -max-age=7 -dry-run
  cfn-cleanup -prefix="myapp-" -profile=dev-account -max-age=7 -delete
  ```

- **Staging account, specific region:**
  ```bash
  cfn-cleanup -prefix="myapp-staging-" -profile=staging-account -region=eu-west-1 -max-age=14 -delete
  ```

**Tip:** Never point the tool at production unless your prefix is narrow and you use protection tags for any stack that must stay.

---

## 6. Protecting stacks that must never be deleted

**Scenario:** A few “ephemeral-prefix” stacks are actually long-lived (e.g. shared dev env, demo).

**Workflow:**

- Tag the stack so `cfn-cleanup` skips it:
  ```bash
  aws cloudformation update-stack \
    --stack-name myapp-feat-shared-dev \
    --use-previous-template \
    --tags Key=cfn-cleanup:protected,Value=true
  ```

- Or add the tag when creating the stack (e.g. in template or `aws cloudformation create-stack ... --tags Key=cfn-cleanup:protected,Value=true`).

- Verify: run with `-dry-run` and confirm the stack is listed as “Skip (protected)”.

---

## Quick reference

| Goal                         | Example command |
|-----------------------------|-----------------|
| List only                   | `cfn-cleanup -prefix="myapp-"` |
| List + age filter           | `cfn-cleanup -prefix="myapp-" -max-age=7` |
| Preview (no delete)         | `cfn-cleanup -prefix="myapp-" -max-age=7 -dry-run` |
| Delete with confirmation   | `cfn-cleanup -prefix="myapp-" -max-age=7 -delete` |
| Delete in CI (no prompt)   | `cfn-cleanup -prefix="myapp-" -max-age=7 -delete -force` |
| Use profile + region       | `cfn-cleanup -prefix="myapp-" -profile=dev -region=us-west-2 -delete` |
| Parallel deletes           | `cfn-cleanup -prefix="myapp-" -delete -concurrency=5` |

---

## Safety checklist

- [ ] Use a prefix of at least 2 characters (enforced by the tool).
- [ ] Run without `-delete` first to see matching stacks.
- [ ] Use `-dry-run` to see what would be deleted and what’s protected.
- [ ] Tag long-lived stacks with `cfn-cleanup:protected=true`.
- [ ] In CI, use a dedicated IAM role with minimal permissions (e.g. only CloudFormation delete for the intended prefixes/accounts).
