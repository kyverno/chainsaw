# Cleanup

A `cleanup` statement is similar to a [finally](./finally.md) statement but will execute after the test finishes executing, while `finally` executes after the step finishes executing.

!!! tip
    All operations of a `cleanup` statement will be executed regardless of the success or failure of each of them.

!!! warning
    A `cleanup` statement is not executed when `skipDelete` is enabled, either globally (with the `--skip-delete` flag or in the [configuration](../configuration/options/cleanup.md)), or for the test or the step. See [always run a cleanup](#always-run-a-cleanup).


## Operations

A `cleanup` statement supports only the following [operations](../operations/index.md):

- [Command](../operations/command.md)
- [Delete](../operations/delete.md)
- [Describe](../operations/helpers/describe.md)
- [Events](../operations/helpers/events.md)
- [Get](../operations/helpers/get.md)
- [Pod logs](../operations/helpers/logs.md)
- [Proxy](../operations/helpers/proxy.md)
- [Script](../operations/script.md)
- [Sleep](../operations/sleep.md)
- [Wait](../operations/helpers/wait.md)

## Always run a cleanup

To run operations at the end of the test even when `skipDelete` is enabled, put them in a dedicated step with `skipDelete: false`.
Cleanup statements run in reverse order, add this step before the steps that need the cleanup so that it runs last:

```yaml
apiVersion: chainsaw.kyverno.io/v1alpha1
kind: Test
metadata:
  name: example
spec:
  steps:
  - name: teardown
    skipDelete: false
    cleanup:
    - script:
        content: kind delete cluster --name dynamic
  - name: setup
    try:
    - script:
        content: kind create cluster --name dynamic
```

A [finally](./finally.md) statement always runs too, but at the end of its step. Don't use it to remove something that later steps need.
