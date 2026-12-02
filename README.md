
# DroidEngine

> Making Linux as powerful as ever, and as simple as it should be.

DroidEngine is an open-source, Linux-native Android container platform designed for simplicity, performance, and customization.

The project aims to provide a Windows-like Android emulator experience on Linux without requiring Docker Engine or Waydroid.

## Development Status

Version: v0.0.1-alpha

This project is currently under active development.

## Current Features

- Custom CLI and daemon
- Unix Socket API
- System information detector
- System compatibility checker
- Independent containerd runtime
- Instance configuration management
- CPU and RAM resource limits
- Android 13 container support
- ADB connectivity
- Android display through scrcpy
- Virtual networking and NAT
- Internet and DNS connectivity
- APK installation
- GitHub REST API integration
- Version checking via CLI

## Planned Features

- Automatic instance startup and shutdown
- Multi-instance Android management
- ARM32 and ARM64 translation
- Hardware GPU acceleration
- Custom ROM management
- Official ROM Store
- Custom storage locations
- Native Qt desktop interface
- Automatic updates
- Linux installer

## Architecture

- Core Engine: Go
- Container Runtime: containerd and runc
- Android Base: ReDroid
- Display: scrcpy
- Resource Management: Cgroups v2
- GUI: Qt 6 (planned)

## Development Hardware

- CPU: Intel Core i5-3230M
- RAM: 8 GB
- GPU: Intel HD Graphics 4000
- GPU: NVIDIA NVS 5200M
- Storage: 256 GB SATA SSD
- OS: Ubuntu 26.04.1 LTS

## Development Milestones

### December 2, 2026

- Successfully launched the first Linux container.
- Verified CPU and RAM resource limits.
- Successfully booted Android 13.
- Connected Android through ADB and scrcpy.
- Established Android internet connectivity.
- Successfully installed an Android APK.

## Known Issues

- ARM32 native translation is incomplete.
- ARM64 compatibility requires further testing.
- Android currently uses software rendering.
- Android startup and networking require manual setup.
- Privileged containers are used for development testing.
- Not ready for production use.

## Project Philosophy

- Linux native
- Free and open-source
- No advertisements
- Lightweight and customizable
- Simple installation
- No terminal required for end users

## GitHub API Integration

DroidEngine uses the GitHub REST API to retrieve available
version tags from its public repository.

To check available versions:

go run ./cmd/droidengine update check

No authentication token is required.

## License

Open-source license to be determined.

## Support

DroidEngine is an independent development project.

Voluntary donations are welcome in the future.
