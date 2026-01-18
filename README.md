# PSC CLI

PSC-CLI is an command-line interface (CLI) tool for searching and working with PSC codes.

---

## Usage

### Display Help
Show available commands and flags:
```BASH
./psccli --help
```

### Initialization
Allows initializing when custom settings are required
```BASH
./psccli init

./psccli init liquibase
```

### Search for PSC Codes
You can search PSC codes and specify output formats.
Supported output types: `yaml`,`json`,`liquibase-psql`

```BASH
./psccli search <query> [--type <output-type>]
```

If you omit `--type`, it defaults to JSON output.

### Fetch PSC Code by Code:
You can search PSC codes and specify output formats.
Supported output types: `yaml`,`json`,`liquibase-psql`
```BASH
./psccli code <code> [--type <output-type>]
```

### Fetch All PSC Codes:
You can search PSC codes and specify output formats.
Supported output types: `yaml`,`json`,`liquibase-psql`
```BASH
./psccli all [--type <output-type>]
```

### Examples

- Fetch code 1005 and output in YAML format
```BASH
./psccli code 1005 --type yaml
```

- Search for code R418 and output in YAML format
```BASH
./psccli search R418 --type yaml
```

Fetch all PSC codes and output in JSON format
```BASH
./psccli all --type json
```

## Contributing to PSC CLI

### Build PSC CLI
Build the executable with go directly:
```BASH
go build -o psccli 
```

Utilizing the Makefile target:

 ```BASH
 make build
 ```


### Run Unit Tests for PSC CLI
```BASH
go test ./...
```
