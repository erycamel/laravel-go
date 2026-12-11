laravel make:migration create_tasks_table --create=tasks

curl -si http://127.0.0.1:8000/api/tasks -H "Accept: application/json"

go test ./tests/feature -v -count=1

GRANT ALL PRIVILEGES ON `profas\_test\_%`.* TO 'admin'@'%';
FLUSH PRIVILEGES;