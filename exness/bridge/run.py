#!/usr/bin/env python3
"""Start the mecx Exness MT5 bridge."""

from __future__ import annotations

import os
from pathlib import Path

from dotenv import load_dotenv
import uvicorn

ROOT = Path(__file__).resolve().parent.parent.parent
load_dotenv(ROOT / ".env")
load_dotenv(Path(__file__).resolve().parent.parent / ".env")

host = os.getenv("BRIDGE_HOST", "127.0.0.1")
port = int(os.getenv("BRIDGE_PORT", "8090"))

if __name__ == "__main__":
    uvicorn.run("app.main:app", host=host, port=port, reload=False)
