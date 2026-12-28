# Emergency Secret Sharing (ESS)

A small tool for splitting a secret among multiple recipients. Primary use case is for emergency access to a master 
password for a password manager.

## Build

On Mac:
```shell
make build
```

For Windows (amd64):
```shell
make build-win
```

## Running

Example: Splitting a secret into 4 parts where 3 parts are needed to reconstruct the secret.
```shell
$ ess split --parts 4 --threshold 3 --outdir out
Enter secret: <secret>
Parts written to <dir>/out
```

Example: Merging a secret from 3 parts
```shell
$ ess merge out/ess_part_1.txt out/ess_part_2.txt out/ess_part_3.txt
Secret: test
```

Example part file:
```
oJIjeymhVk5BzVduOQYJXdCK1SSPXDoQRu7xjJBtCPGTkcpxYUOAQF3sMdRW-Ksuq4U_5D8SFRa_XVEJaBDHdm121zws
```
