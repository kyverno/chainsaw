# Test: `command-script-polling`

Each operation reads the current state and writes the value its next attempt should see.

## Steps

| # | Name | Bindings | Try | Catch | Finally | Cleanup |
|:-:|---|:-:|:-:|:-:|:-:|:-:|
| 1 | [poll-until-ready](#step-poll-until-ready) | 0 | 4 | 0 | 1 | 0 |

### Step: `poll-until-ready`

Verify that only the successful attempt supplies outputs.

#### Try

| # | Operation | Bindings | Outputs | Description |
|:-:|---|:-:|:-:|---|
| 1 | `script` | 0 | 1 | *No description* |
| 2 | `command` | 0 | 0 | *No description* |
| 3 | `script` | 0 | 1 | *No description* |
| 4 | `assert` | 0 | 0 | *No description* |

#### Finally

| # | Operation | Bindings | Outputs | Description |
|:-:|---|:-:|:-:|---|
| 1 | `command` | 0 | 0 | *No description* |

---

