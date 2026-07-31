import requests
import time
import MetaTrader5 as mt5

if not mt5.initialize():
    print("Gagal koneksi MT5")
    quit()

symbol = "EURUSD"
url = "http://localhost:8080/api/v1/tick"

print("Menjalankan Python Bridge ke Core Engine Go...")

while True:
    tick = mt5.symbol_info_tick(symbol)
    if tick is not None:
        payload = {
            "symbol": symbol,
            "bid": tick.bid,
            "ask": tick.ask
        }
        try:
            response = requests.post(url, json=payload)
            print(f"Terkirim: {symbol} Bid={tick.bid} -> Respon Go: {response.status_code}")
        except Exception as e:
            print(f"Gagal mengirim ke Go backend: {e}")
            
    time.sleep(1) # Kirim setiap 1 detik
    