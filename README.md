# MuCoin

MuCoin is a sovereign blockchain built with Cosmos SDK and Ignite, created as the blockchain foundation of the MuCoin ecosystem and inspired by the world of MU Online.

The MuCoin mainnet launched with an initial supply of **32,767,000 MUC**, honoring the legendary maximum character stat value of 32,767.

## Network

| Property | Value |
|---|---|
| Network | MuCoin Mainnet |
| Chain ID | `mucoin-1` |
| Native token | `MUC` |
| Base denomination | `umuc` |
| Decimals | `6` |
| Bech32 prefix | `muc` |
| Daemon | `mucoind` |
| Target block time | Approximately 10 seconds |

## Public endpoints

| Service | Endpoint |
|---|---|
| Website | https://mucoin.org |
| RPC | https://rpc.mucoin.org |
| REST API | https://rest.mucoin.org |
| Discord | https://discord.gg/8aWzhUuFQm |

## Software versions

The current mainnet release is `rewards-v0.7.0`.

| Component | Version |
|---|---|
| Cosmos SDK | `v0.53.6` |
| CometBFT | `v0.38.21` |
| IBC-Go | `v10.4.0` |
| Go module directive | `1.25.10` |

## IBC

MuCoin supports ICS-20 token transfers and has an active IBC connection with Osmosis.

| MuCoin | Osmosis |
|---|---|
| `transfer/channel-0` | `transfer/channel-110556` |
| `connection-0` | `connection-11080` |
| `07-tendermint-0` | `07-tendermint-3729` |

MUC on Osmosis uses the following IBC denomination:

```text
ibc/8B84D6340B0340917D3E2E3A17B4BE962F5593637AD7E42F6AE61D6A00ACE713
```

## Build from source

Install a compatible Go toolchain and clone the repository:

```bash
git clone https://github.com/dasgrid/mucoin.git
cd mucoin
git checkout rewards-v0.7.0
go build -o build/mucoind ./cmd/mucoind
```

Verify the binary:

```bash
./build/mucoind version --long
```

## Network files

Mainnet configuration files are published under:

```text
networks/mucoin-1/
```

This directory contains the canonical genesis file and network connection information.

## Security

Never share or commit mnemonic phrases, validator private keys, node keys, keyring files, passwords, or production environment files.

## License

Licensed under the Apache License 2.0. See [LICENSE](LICENSE).
