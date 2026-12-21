# Otter

Otter is an Operational Transform Textarea (something something for the last 2 letters). Otter is only meant to be shared across LAN. There is very minimal security baked in, so deploy if you don't mind giving away your computer.

The goal is to have a small collaborative editor to work on specifically bash scripts without having to be around a single monitor.

## Building
You can either build locally from source:
```bash
git clone https://github.com/JackDalberg/otter
cd otter
go build ./cmd/otter
```
Or you can install from remote:
```bash
go install github.com/JackDalberg/otter/cmd/otter@latest
```
