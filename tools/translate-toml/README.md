# Translate TOML

This tool is focused on supporting a single aspect of migrating from
the traditional GitLab Runner to Jacamar, translating ECP enhancements from
the original configuration TOML to the new Jacamar specific format. We are
**only** targeting support for shell/batch executors that may be configured
with setuid enhancements. Do not expect other aspects of the configuration
to be properly translated by this tool as in many cases they may still
exists solely in the runner's configuration file.

To run simply `go run` and supply the path to the current `config.toml` file
via an argument. You will be prompted for input though the process:

```shell
$ go run translate-toml.go /etc/gitlab-runner/config.toml
Currently configured runners

0 - Custom Executor Test
1 - Shell Runner
2 - Runner Translation Test
Select index of runner: 2

Beginning translation process...
Process completed

Configuration file created: /ecp-ci/jacamar-ci/tools/translate-toml/jacamar-config-829225358.toml
```

Warning messages regarding untranslatable aspects of the configuration will
be prompted and it is expected that they are addressed before using
the configuration with Jacamar to avoid unexecuted results.

```shell
Beginning translation process...
Unable to identify specific batch system for executor, please address manually ([genera].executor)
A data directory must be specified in order for Jacamar CI to function, please address manually ([genera].data_dir)
Process completed
```

Please note that even if not in use, all configurations will appear in the
generated `jacamar-config-*.toml` file. These can safely be
removed but should provide an idea of Jacamar's currently supported
configuration options.

Remember that you will still need to establish and configure a custom executor.
Additionally, there are other aspects of Jacamars configuration that were
not found in the original ECP enhancements and have been added to provide
additionally functionality. Please see the
[official ECP CI documentation](https://ecp-ci/gitlab.io) for more details.
