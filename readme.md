
# Autofill Tool

A lightweight Windows utility that allows you to quickly paste your profile information (name, email, skills, etc.) into any form using NumPad hotkeys. Perfect for job applications, registration forms, and repetitive data entry tasks.

## Features

- 🔢 **NumPad Hotkeys** - Press NumPad keys to instantly paste pre-configured information
- 📋 **Profile Management** - Load profile from JSON or enter manually
- ⚡ **Fast & Lightweight** - Minimal memory footprint with instant paste functionality
- 🔒 **Secure** - No data storage beyond local profile file
- 🎯 **Universal Input** - Works in any application (browsers, forms, text editors, etc.)

## Hotkey Mapping

| Hotkey | Field |
|--------|-------|
| NumPad 1 | Full Name |
| NumPad 2 | Email |
| NumPad 3 | Phone |
| NumPad 4 | College |
| NumPad 5 | Degree |
| NumPad 6 | Skills |
| NumPad 7 | GitHub |
| NumPad 8 | LinkedIn |
| NumPad 9 | Address |
| NumPad 0 | Exit Application |

## Installation

### Prerequisites
- Windows operating system
- Go 1.16 or higher (for building from source)

### Build from Source
```bash
git clone https://github.com/yourusername/autofill-tool.git
cd autofill-tool
go build -o autofill.exe main.go

## Json syntax
`{
  "name": "Siddhant Jain",
  "email": "siddhantjainmvm@gmail.com",
  "phone": "6232799390",
  "college": "LNCT Group of Colleges (LNCTE)",
  "degree": "B.Tech. in Computer Science",
  "skills": "React, Next.js, TypeScript, Tailwind CSS, FastAPI, Node.js, Express, Flask, Python, PostgreSQL, MongoDB, Redis, Scikit-Learn, Pandas, LangChain, Ollama, Docker, Nginx, Azure, WebSockets",
  "github": "https://github.com/CoolSidOfficial",
  "linkedin": "https://www.linkedin.com/in/siddhant-jain-coolsidofficial/",
  "address": "Bhopal, Madhya Pradesh, India"
}`# autofill-tool
