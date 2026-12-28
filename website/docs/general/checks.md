# Operation checks

Considering an operation's success or failure is not always as simple as checking an error code.

- Sometimes an operation can fail but the failure is what you expected, hence the operation should be reported as successful.
- Sometimes an operation can succeed but the result is not what you expected, in this case, the operation should be reported as a failure.

To support those kinds of use cases, some operations support additional checks to evaluate the operation result against an [assertion tree](https://kyverno.github.io/kyverno-json/latest/intro/).

## Input model

Different operations have a different model passed through the assertion tree.

Please consult the [Built-in bindings](../reference/builtins.md) reference documentation to learn what is available depending on the operation.

## Expect vs Check

While a simple check is enough to determine the result of a single operation, we needed a more advanced construct to cover `apply`, `create`, `delete`, `patch` and `update` operations. Those operations can operate on files containing [multiple resources](./references.md) and every resource can lead to a different result and expectation.

### Check

The example below uses a simple check. The operation is expected to fail (`($error != null): true`):

```yaml
apiVersion: chainsaw.kyverno.io/v1alpha1
kind: Test
metadata:
  name: example
spec:
  steps:
  - try:
    - script:
        content: |
          exit 1
        check:
          # an error is expected, this will:
          # - succeed if the operation failed
          # - fail if the operation succeeded
          ($error != null): true
```

#### Polling a command or script

By default, `command` and `script` run once. Set `pollInterval` to a positive duration to run the operation again when its `check` fails. Only use this for operations that are safe to repeat.

Chainsaw waits for stdout and stderr to close before checking a successful command. If a background process inherits these streams, it can delay the check until timeout.
Wait for background processes to finish or redirect both streams and manage their cleanup yourself. Child processes can outlive the shell.

For example, a service might respond with `{"ready": false}` while it starts. This command checks immediately and then every two seconds for up to a minute.

```yaml
- command:
    entrypoint: curl
    args: [-sS, https://service.example.test/status]
    pollInterval: 2s
    timeout: 1m
    check:
      (json_parse($stdout).ready): true
```

The operation's `timeout` covers all attempts, including the time spent waiting. If omitted, the configured `exec` timeout applies.
An execution error, such as a nonzero exit code, stops polling immediately. Chainsaw briefly drains any buffered output on failure, so the last diagnostics may be incomplete. Only the successful attempt supplies `outputs`.
On timeout, Chainsaw reports the last failed check and its stdout and stderr when available. If the first attempt times out before the check runs, the report can include partial output.
Set `skipLogOutput: true` to hide stdout, stderr and expression error details that could reveal their values. Chainsaw still reports which stage failed. Use `skipCommandOutput: true` to also hide the invocation.

### Expect

To support more granular checks we use the `expect` field that contains an array of [Expectations](../reference/apis/chainsaw.v1alpha1.md#chainsaw-kyverno-io-v1alpha1-Expectation).

Every expectation is made of an optional `match` combined with a `check` statement.

This way it is possible to control the scope of a `check`:

```yaml
apiVersion: chainsaw.kyverno.io/v1alpha1
kind: Test
metadata:
  name: example
spec:
  steps:
  - try:
    - create:
        file: resources.yaml
        expect:
        - match:
            # this check applies only if the match
            # statement below evaluates to `true`
            apiVersion: v1
            kind: ConfigMap
          check:
            # an error is expected, this will:
            # - succeed if the operation failed
            # - fail if the operation succeeded
            ($error != null): true
```

In the test above, only config maps are expected to fail. If the `resources.yaml` file contains other type of resources they are supposed to be created without error (if an error happens for a non config map resource, the operation will be considered a failure).
