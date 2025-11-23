# ESP-Reed-Watcher

A simple Go project for monitoring my [ESP-01-based reed switches](https://github.com/smegg99/ESPREED01)

## Installation

Run the install script to compile go binary and set up systemd user service:

```sh
./install.sh
```

When the status of the esp-reed switch changes (open/close), a notification will be sent via the notify-send command.

## The ESP Reed

![Project Image](image.jpeg)
