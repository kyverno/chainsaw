# Sharding

If for some reason you need to distribute tests execution across different shards, Chainsaw can be instructed to run only a chunk of the discovered tests with 
`--shard-index` and `--shard-count` flags.

`--shard-count` defines the total number of shards and `--shard-index` defines the current shard.

The shard index starts at 0. When `--shard-count` is greater than 0, `--shard-index` must be between 0 and `--shard-count` minus 1, and Chainsaw returns an error for any other value. Chainsaw ignores `--shard-index` when `--shard-count` is 0 or omitted.

Those flags are used to determine the chunk of tests that need to be executed.

## Configuration

!!! note
    Sharding can't be configured with a configuration file.

### With flags

```bash
chainsaw test       \
  --shard-count 4   \
  --shard-index 2
```
