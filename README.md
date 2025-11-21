# Student API

## Table of Contents
- [Installation](#installation)
- [Requirements](#requirements)
- [How to Run](#how-to-run)
- [Building for Different Platforms](#building-for-different-platforms)
- [Project Structure](#project-structure)

## Installation

1. **Install Go**: Make sure you have Go installed on your machine. You can download it from the [official Go website](https://golang.org/dl/).

2. **Clone the Repository**: Clone this repository to your local machine using:
   ```sh
   git clone https://github.com/shumbushojeanbaptiste/GO_application_v1.0.git
```

## Setting Up the Go Environment

Before you can run the project, you need to set up your Go environment:

1. **Install Go**: Download and install Go from the [official Go website](https://golang.org/dl/). Follow the installation instructions for your operating system.

2. **Set Up Go Workspace**:
   - Create a directory for your Go workspace. For example:
     ```sh
     mkdir -p $HOME/go
     ```
   - Set the `GOPATH` environment variable to point to your Go workspace. You can add the following lines to your shell profile (e.g., `.bashrc`, `.bash_profile`, or `.zshrc`):
     ```sh
     export GOPATH=$HOME/go
     export PATH=$PATH:$GOPATH/bin
     ```
   - Reload your shell configuration:
     ```sh
     source ~/.bashrc  # or source ~/.bash_profile or source ~/.zshrc
     ```

3. **Verify Installation**: Open a terminal and run:
   ```sh
   go version
```