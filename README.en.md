_Читать на русском: [README.md](README.md)_

# clank

A small CLI agent for the terminal.

```bash
dmesg | tail -50 | clank "what's wrong here"
clank "why doesn't grub see the second disk"
```

Works with any OpenAI-compatible API: cloud providers, local Ollama / LocalAI / vLLM.


## What it can do

- Answers questions in plain text, no markdown garbage (depends on the model).
- Reads context from a pipe: logs, diffs, output of any commands.
- Remembers the conversation within the terminal tab — `clank -r "now this way"`.
- Can look at files, edit them and run commands itself.
- If the question is unclear — asks back, suggests options.
- Understands images: `clank -i screen.png "what's wrong here"`. A model with vision can open an on-disk image itself.
- Interactive prompt: `clank` with no arguments, or `clank shell`.
- Settings in the browser: `clank config serve-dashboard` (defaults to `localhost:26000`).


## Installation

Release builds are on the releases page: https://github.com/Gangsta0607/clank/releases
Put the binary on your PATH and you're good to go.

## Install from source

```bash
git clone https://github.com/Gangsta0607/clank.git
cd clank
make
sudo make install
```


## Quick start

```bash
clank config create home --api-url https://api.example.com --api-key sk-... \
  --model some-model --tools true --vision true
clank "connection check"
```

`clank models` lists what the provider offers. If you have several providers — create a profile for each (`clank config create ...`) and switch between them (`clank config use ...`); for a single run use `-p <profile>`.

What the model may do is set by the mode:

- `0` — text only, no tools (default)
- `R` — reads anywhere run freely, writes and commands ask
- `W` — reads and writes anywhere run freely, commands ask
- `X` — everything without asking

`clank mode R` saves the mode. For a single run — `-0`, `-R`, `-W` or `-X`; that is not saved.

`clank` or `clank shell` opens a prompt. `/mode`, `/model`, `/profile` and `/reasoning` apply only to that session. The first question has no history, later ones continue it. `/clear` drops the context, `/exit` leaves.


The full list of commands and flags is in the built-in help:

```bash
clank help
```

## License

MIT / Public Domain.
