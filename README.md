# go-evm-tools

This is a collection of Go tools to interact with EVM artifacts.

## Fork

This is a fork of the tooling originally built
in the [OP-Stack monorepo](https://github.com/ethereum-optimism/optimism).

Some changes were made:
- `srcmap` is based on `op-chain-ops/srcmap`
  - Tracer code is split off
- `solc` is based on `op-chain-ops/solc`
  - ABI parsing is deferred
- `foundry` is based on `op-chain-ops/foundry`
  - Bytecode parsing is deferred, to allow for linking.
  - Typing of advanced artifact data (AST, ABI, etc.) is deferred,
    to de-duplicate with the `solc` package, and speed up artifact loading.

This fork is coupled to `go-ethereum` instead of `op-geth`.
In the future we decouple entirely from geth to be even more flexible
(`foundry` package uses some util / state related types).

## License

MIT, see [`LICENSE`](./LICENSE) file.
