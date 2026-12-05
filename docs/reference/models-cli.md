(models-cli)=

# Command line interface (CLI)

Use the CLI to check the status of an inference snap, configure it, and select an engine or model.
Replace `<inference-snap>` in the examples with the name of your installed snap, such as `gemma3`.

## Global options

Use `--help` or `-h` to list the commands available in your snap or to see the options for one command.
Use `--verbose` or `-v` to enable verbose logging.

```shell
gemma3 --help
gemma3 use-engine --help
```

## Basic commands

### `status`

Show the active engine and model, service status, available endpoints, and notices.
The default output is YAML.
Use `--format=json` for JSON or `--wait-for-components` to wait for engine components to finish installing before reporting status.

```shell
<inference-snap> status
```

### `chat`

Start a text chat session with the snap's server.
This command is available when the snap enables the chat feature.

```shell
<inference-snap> chat
```

### `webui`

Open the snap's web interface in your default browser.
This command is available when the snap enables the web UI feature.

```shell
<inference-snap> webui
```

## Configuration commands

### `get`

Print a configuration value by key, or omit the key to list all configuration values as YAML.

```shell
<inference-snap> get [<key>]
```

### `set`

Override one or more configuration values.
Use `--no-restart` to defer restarting the snap or `--assume-yes` to accept prompts.

```shell
sudo <inference-snap> set <key>=<value> [<key>=<value> ...]
```

### `unset`

Remove a user override to restore the package or engine default.
If the key has no default, it is removed.
The `--no-restart` and `--assume-yes` options also apply to this command.

```shell
sudo <inference-snap> unset <key>
```

## Management commands

(list-engines)=

### `engines`

List the available engines and their compatibility with the host.
The default table marks the active engine with an asterisk (`*`).
Use `--format=json` for JSON.

```shell
<inference-snap> engines
```

(show-engine)=

### `engine`

Show details of the active engine, or specify an engine to inspect its supported devices, configuration, and compatibility.
The default output is YAML.
Use `--format=json` for JSON.

```shell
<inference-snap> engine [<engine>]
```

### `use-engine`

Select an engine by name, use `--auto` to select a compatible engine for the host, or use `--fix` to repair the current selection.

```shell
sudo <inference-snap> use-engine <engine>
sudo <inference-snap> use-engine --auto
sudo <inference-snap> use-engine --fix
```

With `--auto`, add `--components` to consider pre-installed components.
With `--auto` or `--fix`, use `--fallback=<engine>` to specify a fallback engine.
Switching engines may prompt you to install missing components and restart the snap.
Use `--assume-yes` to accept prompts or `--no-restart` to defer restarting.

### `models`

List the models supported by the active engine.
Use `--all` to include models supported by other engines.
The default table marks the active model with an asterisk (`*`).
Use `--format=json` for JSON.

```shell
<inference-snap> models
```

### `model`

Show details of the active model, or specify a model by name or alias.
The default output is YAML.
Use `--format=json` for JSON.

```shell
<inference-snap> model [<model>]
```

### `use-model`

Select a model by name or alias.
The snap may prompt you to install missing components or restart the service.
Use `--assume-yes` to accept prompts or `--no-restart` to defer restarting.

```shell
sudo <inference-snap> use-model <model>
```

## Additional commands

(show-machine)=

### `machine`

Show the host's hardware and compute resources.
The default output is YAML.
Use `--format=json` for JSON.

```shell
<inference-snap> machine
```

### `prune-cache`

Remove installed components that the current selection no longer needs.
Use `--engine=<engine>` to limit pruning to an inactive engine or `--assume-yes` to skip confirmation.
The snap system may reclaim disk space later.

```shell
sudo <inference-snap> prune-cache
```

### `version`

Show the snap and CLI versions.
The default output is YAML.
Use `--format=json` for JSON.

```shell
<inference-snap> version
```
