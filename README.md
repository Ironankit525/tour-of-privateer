# A Tour of Privateer

Why did two checks return exit code **1** when only one said **Failed**?

[Download the tour ZIP](https://github.com/Ironankit525/tour-of-privateer/archive/refs/heads/main.zip), extract it and open **index.html** in a browser. No account, server or install is needed to read the ten lessons. You can also [save just the standalone HTML](https://raw.githubusercontent.com/Ironankit525/tour-of-privateer/main/index.html).

1. Open **Read a result**. Switch between **zero** and **unknown**.
2. Expand **View assessment log**. Compare the result, message and requirement.
3. Open **Write a step**. Follow the highlighted branch in Go and then try **one**.
4. Review the publishing checklist. The prototype never publishes a plugin.

![The recorded zero target, with its requirement ID, message and exit status](docs/zero.png)

This is Ankit Kumar’s independent OpenSSF Winter 2027 mentorship prototype. The browser replays recorded results. The Go code is a real local Privateer SDK plugin. Its catalog and branch settings are invented for teaching. It never inspects a live repository. The optional registry example in lesson 2 is separate from the local exercise.

## Reproduce the run

Tested on macOS arm64 with [pvtr v0.26.0](https://github.com/privateerproj/pvtr/releases/tag/v0.26.0), Go 1.27.4, [Privateer SDK v1.37.0](https://github.com/privateerproj/privateer-sdk/releases/tag/v1.37.0) and Python 3. Use a clean checkout with pvtr and Go on your PATH. The first build downloads Go dependencies. Use a shell without Privateer overrides for repeatable results.

```sh
git clone https://github.com/Ironankit525/tour-of-privateer.git
cd tour-of-privateer
pvtr version
python3 verify.py
```

The verifier runs the Go tests, builds the plugin, installs it into a temporary directory and validates the config. It runs each target separately and compares selected fields against the saved reports and embedded log excerpts. A check can emit errors on purpose. Look for these three lines and a successful verifier exit.

| Target | Minimum required approvals | Result | CLI exit |
| --- | --- | --- | --- |
| [one](recorded/one.json) | 1 | Passed | 0 |
| [zero](recorded/zero.json) | 0 | Failed | 1 |
| [unknown](recorded/unknown.json) | unavailable | Needs Review | 1 |

For a manual run, use the following commands from the repository root.

```sh
go test -v ./...
go build -o review-lab .
mkdir -p .lab/bin
pvtr install --local ./review-lab -b "$PWD/.lab/bin"
pvtr list -b "$PWD/.lab/bin"
pvtr config validate -b "$PWD/.lab/bin" -c config.yml
pvtr run -b "$PWD/.lab/bin" -c config.yml --target one -o json
echo "$?"
```

Open `evaluation_results/one/one.json`. Repeat with `--target zero` and `--target unknown` and inspect their corresponding paths. Read the status immediately after the run. A shell configured to stop on nonzero status may exit before you can print it. To debug directly, use `./review-lab debug --target one -c config.yml -l info`. Rebuild and reinstall after a code change. This exercise uses your local build, outside the signed registry workflow. No token is required. Do not weaken a managed machine’s plugin policy to run the example.

## What to read

- [config.yml](config.yml) selects three fictional observations. [The catalog](catalogs/tour.yaml) defines one requirement, TOUR.C01.AR01.
- [main.go](main.go) separates parsing, assessment and SDK registration. [Tests](main_test.go) cover zero, one, two, unavailable, and malformed inputs. The Go step returns Undetermined for missing evidence. The recorded JSON omits the confidence field in that case.
- [The CLI tutorial](https://privateerproj.com/tutorials/first-run/) and [plugin guide](https://privateerproj.com/how-to/build-a-plugin/) describe the broader workflows. The walkthrough is inspired by [A Tour of Go](https://go.dev/tour/welcome/1).

## Try the generator separately

With the template checkout at the indicated revision, run this from the tour root. Choose two fresh sibling directories. Generation can fetch Go modules and rewrite files. The generated scaffold is separate from this compact plugin.

```sh
git clone https://github.com/privateerproj/plugin-generator-templates ../review-templates
git -C ../review-templates checkout 2a07f2b244bee827223ab5b9024f27e614790e25
pvtr generate-plugin -p catalogs/tour.yaml -n review-lab -g YOUR_GITHUB_NAME \
  -o ../fresh-review --local-templates "$PWD/../review-templates"
```

Replace YOUR_GITHUB_NAME first. Find the generated Suite_TOUR entry for TOUR.C01.AR01. Its placeholder has no access to the branch setting. Compare it with RequireApproval in main.go. The generator updates dependencies, so record the resulting go.mod and go.sum before comparing builds.

This prototype stops at release planning. The plugin is local and has no registry identity. No grc.store publication or upstream endorsement is implied.
