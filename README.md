# Go-Notion Contact Bridge

Client Ping is a simple `third-party API` for handling contact forms on portfolios and websites. It lets developers receive messages without building a backend, with support for validation and notifications via email or webhooks.

---

## Overview

This API allows any frontend contact form to send submissions directly to a Notion database. Built with Go for speed and reliability, it utilizes concurrency to ensure a seamless user experience.

### Key Features:

- **Asynchronous Processing**: Uses Go Channels and Goroutines to send data to Notion without blocking the user response.
- **Clean Architecture**: Organized into `cmd`, `internal`, and `model` layers for scalability and maintainability.
- **Secure**: Implements environment variable management for sensitive API keys.
- **Professional Logging**: Built-in logging system to monitor submission activities.
