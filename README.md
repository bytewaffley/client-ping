# Go-Notion Contact Bridge

A high-performance, asynchronous backend service built with **Go** to bridge website contact forms with **Notion Databases**. This project is part of my Go Learning Journey Capstone Project.

---

## Overview

This API allows any frontend contact form to send submissions directly to a Notion database. Built with Go for speed and reliability, it utilizes concurrency to ensure a seamless user experience.

### Key Features:

- **Asynchronous Processing**: Uses Go Channels and Goroutines to send data to Notion without blocking the user response.
- **Clean Architecture**: Organized into `cmd`, `internal`, and `model` layers for scalability and maintainability.
- **Secure**: Implements environment variable management for sensitive API keys.
- **Professional Logging**: Built-in logging system to monitor submission activities.
