import asyncio
import websockets
import sys

async def send_audio(file_path):
    uri = "ws://localhost:9000/audio"
    try:
        # Подключается к вебсокету
        async with websockets.connect(uri) as websocket:
            # Читает аудиофайл
            with open(file_path, "rb") as f:
                data = f.read()
                print(f"Отправляется {len(data)} байт...")
                # Отправляет данные на сервер
                await websocket.send(data)
                print("Аудио передано успешно")
    except Exception as e:
        print(f"Ошибка: {e}")

if __name__ == "__main__":
    # Проверяет что передан путь к файлу
    if len(sys.argv) != 2:
        print("Использование: python test_client.py <аудио_файл>")
        sys.exit(1)
    asyncio.run(send_audio(sys.argv[1]))