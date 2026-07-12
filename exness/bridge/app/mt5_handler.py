"""MetaTrader 5 handler — API compatible with akivajp/mt5-bridge."""

from __future__ import annotations

import logging
import os
import sys
from typing import Dict, List, Optional, Tuple

logger = logging.getLogger(__name__)

if sys.platform == "win32":
    try:
        import MetaTrader5 as mt5
    except ImportError:
        mt5 = None
        logger.warning("MetaTrader5 package not found")
else:
    mt5 = None


class MT5Handler:
    def __init__(
        self,
        program_path: Optional[str] = None,
        login: Optional[int] = None,
        password: Optional[str] = None,
        server: Optional[str] = None,
    ):
        self.connected = False
        self.program_path = program_path or os.getenv("MT5_PATH") or None
        self.login = login
        self.password = password
        self.server = server

        if self.login is None:
            raw = os.getenv("MT5_LOGIN", "").strip()
            if raw:
                self.login = int(raw)
        if self.password is None:
            self.password = os.getenv("MT5_PASSWORD") or None
        if self.server is None:
            self.server = os.getenv("MT5_SERVER") or None

    def initialize(self) -> bool:
        if mt5 is None:
            logger.error("MetaTrader5 is only available on Windows")
            self.connected = False
            return False

        init_args: Dict[str, str] = {}
        if self.program_path:
            init_args["path"] = self.program_path

        if not mt5.initialize(**init_args):
            logger.error("initialize() failed: %s", mt5.last_error())
            self.connected = False
            return False

        if self.login and self.password and self.server:
            if not mt5.login(login=self.login, password=self.password, server=self.server):
                logger.error("login failed for #%s: %s", self.login, mt5.last_error())
                self.connected = False
                return False
            logger.info("MT5 login successful: %s", self.login)

        self.connected = True
        logger.info("MT5 initialized")
        return True

    def check_connection(self) -> bool:
        if mt5 is None:
            return False
        if not mt5.terminal_info():
            self.connected = False
            logger.warning("MT5 connection lost, reconnecting...")
            return self.initialize()
        self.connected = True
        return True

    def shutdown(self) -> None:
        if mt5 is not None:
            mt5.shutdown()
        self.connected = False

    def _ensure_symbol(self, symbol: str) -> bool:
        if not mt5.symbol_select(symbol, True):
            logger.error("symbol_select failed for %s: %s", symbol, mt5.last_error())
            return False
        return True

    def get_tick(self, symbol: str) -> Optional[Dict]:
        if not self.connected and not self.initialize():
            return None
        if not self._ensure_symbol(symbol):
            return None

        tick = mt5.symbol_info_tick(symbol)
        if tick is None:
            logger.error("symbol_info_tick failed for %s: %s", symbol, mt5.last_error())
            return None

        return {
            "time": int(tick.time),
            "time_msc": int(tick.time_msc),
            "bid": float(tick.bid),
            "ask": float(tick.ask),
            "last": float(tick.last),
            "volume": int(tick.volume),
        }

    def get_account_info(self) -> Optional[Dict]:
        if not self.connected and not self.initialize():
            return None

        info = mt5.account_info()
        if info is None:
            logger.error("account_info failed: %s", mt5.last_error())
            return None

        return {
            "login": int(info.login),
            "balance": float(info.balance),
            "equity": float(info.equity),
            "margin": float(info.margin),
            "margin_free": float(info.margin_free),
            "margin_level": float(info.margin_level),
            "leverage": int(info.leverage),
            "currency": str(info.currency),
            "server": str(info.server),
        }

    def get_positions(
        self,
        symbols: Optional[List[str]] = None,
        magic: Optional[int] = None,
    ) -> Optional[List[Dict]]:
        if not self.connected and not self.initialize():
            return None

        positions = mt5.positions_get()
        if positions is None:
            return []

        out: List[Dict] = []
        for pos in positions:
            pos_magic = int(getattr(pos, "magic", 0))
            if magic is not None and pos_magic != magic:
                continue
            if symbols is not None and pos.symbol not in symbols:
                continue
            out.append(
                {
                    "ticket": int(pos.ticket),
                    "symbol": pos.symbol,
                    "type": "BUY" if pos.type == mt5.ORDER_TYPE_BUY else "SELL",
                    "volume": float(pos.volume),
                    "price_open": float(pos.price_open),
                    "comment": str(getattr(pos, "comment", "")),
                    "magic": pos_magic,
                    "sl": float(pos.sl),
                    "tp": float(pos.tp),
                    "price_current": float(pos.price_current),
                    "profit": float(pos.profit),
                    "time": int(pos.time),
                    "time_msc": int(getattr(pos, "time_msc", 0)),
                }
            )
        return out

    def send_order(
        self,
        symbol: str,
        order_type: str,
        volume: float,
        sl: float = 0.0,
        tp: float = 0.0,
        comment: str = "",
        magic: int = 234000,
    ) -> Tuple[Optional[int], Optional[str]]:
        if not self.connected and not self.initialize():
            return None, "MT5 not connected"

        tick = self.get_tick(symbol)
        if tick is None:
            return None, f"tick unavailable for {symbol}"

        side = order_type.upper()
        if side not in ("BUY", "SELL"):
            return None, "type must be BUY or SELL"

        mt5_type = mt5.ORDER_TYPE_BUY if side == "BUY" else mt5.ORDER_TYPE_SELL
        price = tick["ask"] if side == "BUY" else tick["bid"]

        base_request = {
            "action": mt5.TRADE_ACTION_DEAL,
            "symbol": symbol,
            "volume": volume,
            "type": mt5_type,
            "price": price,
            "sl": sl,
            "tp": tp,
            "deviation": 20,
            "magic": magic,
            "comment": comment,
            "type_time": mt5.ORDER_TIME_GTC,
        }

        invalid_fill = getattr(mt5, "TRADE_RETCODE_INVALID_FILL", 10030)
        fillings = [None, mt5.ORDER_FILLING_IOC, mt5.ORDER_FILLING_FOK, mt5.ORDER_FILLING_RETURN]
        last_error: Optional[str] = None

        for filling in fillings:
            request = dict(base_request)
            if filling is not None:
                request["type_filling"] = filling
            result = mt5.order_send(request)
            if result is None:
                last_error = f"order_send returned None: {mt5.last_error()}"
                break
            if result.retcode == mt5.TRADE_RETCODE_DONE:
                return int(result.order), None
            last_error = f"{result.retcode}: {result.comment}"
            if int(result.retcode) == int(invalid_fill) or "filling" in str(result.comment).lower():
                continue
            break

        return None, last_error or "order failed"

    def close_position(self, ticket: int) -> Tuple[bool, str]:
        if not self.connected and not self.initialize():
            return False, "MT5 not connected"

        positions = mt5.positions_get(ticket=ticket)
        if not positions:
            return False, f"position {ticket} not found"

        pos = positions[0]
        symbol = pos.symbol
        volume = pos.volume
        order_type = mt5.ORDER_TYPE_SELL if pos.type == mt5.ORDER_TYPE_BUY else mt5.ORDER_TYPE_BUY

        tick = self.get_tick(symbol)
        if tick is None:
            return False, f"tick unavailable for {symbol}"

        price = tick["bid"] if order_type == mt5.ORDER_TYPE_SELL else tick["ask"]

        base_request = {
            "action": mt5.TRADE_ACTION_DEAL,
            "symbol": symbol,
            "volume": volume,
            "type": order_type,
            "position": ticket,
            "price": price,
            "deviation": 20,
            "magic": int(getattr(pos, "magic", 234000)),
            "comment": "mecx close",
            "type_time": mt5.ORDER_TIME_GTC,
        }

        invalid_fill = getattr(mt5, "TRADE_RETCODE_INVALID_FILL", 10030)
        fillings = [None, mt5.ORDER_FILLING_IOC, mt5.ORDER_FILLING_FOK, mt5.ORDER_FILLING_RETURN]
        last_error = "close failed"

        for filling in fillings:
            request = dict(base_request)
            if filling is not None:
                request["type_filling"] = filling
            result = mt5.order_send(request)
            if result is None:
                last_error = f"order_send returned None: {mt5.last_error()}"
                continue
            if result.retcode == mt5.TRADE_RETCODE_DONE:
                return True, "ok"
            last_error = f"{result.retcode}: {result.comment}"
            if int(result.retcode) == int(invalid_fill) or "filling" in str(result.comment).lower():
                continue
            break

        return False, last_error
