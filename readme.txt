# Запустить сервисы (Nginx + Go-серверы + UDP-приёмник)
docker-compose up --build

# Активировать виртуальную среду клиента
source venv/bin/activate

# Отправить аудио файл на сервер
python test_client.py [путь к файлу от корня]
(Пример с тестовым файлом: python test_client.py air-raid-siren-225303.mp3)

# Воспроизвести переданный аудио файл
sudo apt install ffmpeg — если не установлен
ffplay -autoexit ./audio/[название файла] — воспроизвести любой присланный файл
ffplay -autoexit -nodisp -vn "$(ls -t ./audio/audio_*.stream | head -n1)" — воспроизвести последний присланный файл