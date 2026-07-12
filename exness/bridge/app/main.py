"""FastAPI bridge — endpoints aligned with akivajp/mt5-bridge."""

from __future__ import annotations

import asyncio
import os
import sys
from typing import List, Optional

from fastapi import Depends, FastAPI, Header, HTTPException, Query
from pydantic import BaseModel, Field

from .mt5_handler import MT5Handler

app = FastAPI(title="mecx Exness MT5 Bridge", version="1.0.0")
handler = MT5Handler()
api_key = os.getenv("BRIDGE_API_KEY", "").strip()


def require_api_key(x_api_key: Optional[str] = Header(default=None, alias="X-API-Key")) -> None:
    if not api_key:
        return
    if x_api_key != api_key:
        raise HTTPException(status_code=401, detail="invalid API key")


class Tick(BaseModel):
    time: int
    time_msc: int
    bid: float
    ask: float
    last: float
    volume: int


class Account(BaseModel):
    login: int
    balance: float
    equity: float
    margin: float
    margin_free: float
    margin_level: float
    leverage: int
    currency: str
    server: str


class Position(BaseModel):
    ticket: int
    symbol: str
    type: str
    volume: float
    price_open: float
    comment: str
    magic: int
    sl: float
    tp: float
    price_current: float
    profit: float
    time: int
    time_msc: int


class OrderRequest(BaseModel):
    symbol: str
    type: str = Field(description="BUY or SELL")
    volume: float
    sl: float = 0.0
    tp: float = 0.0
    comment: str = "mecx"
    magic: int = 234000


class CloseRequest(BaseModel):
    ticket: int


async def monitor_connection() -> None:
    while True:
        try:
            if sys.platform == "win32" and not handler.check_connection():
                await asyncio.sleep(5)
            else:
                await asyncio.sleep(5)
        except Exception as exc:
            print(f"connection monitor error: {exc}")
            await asyncio.sleep(5)


@app.on_event("startup")
async def startup() -> None:
    if sys.platform != "win32":
        print("Non-Windows: MT5 disabled (bridge runs in stub mode)")
        return
    if not handler.initialize():
        print("WARNING: MT5 init failed on startup; will retry in background")
    asyncio.create_task(monitor_connection())


@app.on_event("shutdown")
async def shutdown() -> None:
    handler.shutdown()


@app.get("/health")
def health() -> dict:
    return {"status": "ok", "mt5_connected": handler.connected, "platform": sys.platform}


@app.get("/tick/{symbol}", response_model=Tick)
def get_tick(symbol: str) -> Tick:
    tick = handler.get_tick(symbol)
    if tick is None:
        raise HTTPException(status_code=500, detail=f"failed to get tick for {symbol}")
    return Tick(**tick)


@app.get("/account", response_model=Account, dependencies=[Depends(require_api_key)])
def get_account() -> Account:
    account = handler.get_account_info()
    if account is None:
        raise HTTPException(status_code=500, detail="failed to get account info")
    return Account(**account)


@app.get("/positions", response_model=List[Position], dependencies=[Depends(require_api_key)])
def get_positions(
    symbols: Optional[str] = Query(default=None),
    magic: Optional[int] = Query(default=None),
) -> List[Position]:
    symbol_list = None
    if symbols:
        symbol_list = [s.strip() for s in symbols.split(",") if s.strip()] or None
    positions = handler.get_positions(symbols=symbol_list, magic=magic)
    if positions is None:
        raise HTTPException(status_code=500, detail="failed to get positions")
    return [Position(**p) for p in positions]


@app.post("/order", dependencies=[Depends(require_api_key)])
def send_order(order: OrderRequest) -> dict:
    ticket, err = handler.send_order(
        order.symbol,
        order.type,
        order.volume,
        order.sl,
        order.tp,
        order.comment,
        magic=order.magic,
    )
    if ticket is None:
        raise HTTPException(status_code=500, detail=err or "order failed")
    return {"status": "ok", "ticket": ticket}


@app.post("/close", dependencies=[Depends(require_api_key)])
def close_position(req: CloseRequest) -> dict:
    ok, msg = handler.close_position(req.ticket)
    if not ok:
        raise HTTPException(status_code=500, detail=msg)
    return {"status": "ok"}
