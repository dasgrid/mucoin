# MuCoin Mainnet

## Network information

| Property | Value |
|---|---|
| Chain ID | `mucoin-1` |
| Native denomination | `umuc` |
| Display denomination | `MUC` |
| Decimals | `6` |
| Bech32 prefix | `muc` |
| Minimum gas price | `0.0025umuc` |
| Unbonding time | `604800s` |
| Maximum validators | `50` |

## Public services

```text
RPC:  https://rpc.mucoin.org
REST: https://rest.mucoin.org
P2P:  169.58.22.139:26656
```

## Persistent peer

```text
32361fe4a8e26a1096261c031a951ed31bb07598@169.58.22.139:26656
```

## Genesis

The canonical mainnet genesis file will be available as:

```text
networks/mucoin-1/genesis.json
```

A public static copy will also be hosted at:

```text
https://mucoin.org/networks/mucoin-1/genesis.json
```

## SHA-256

```text
87ebb6ceefd4d9a96c23bcefd0481e2c00efb2e2f155ce509944d9d38d9e2e55
```

Verify the file with:

```bash
cd networks/mucoin-1
sha256sum -c genesis.sha256
```

Operators should verify the SHA-256 checksum before starting a node.
