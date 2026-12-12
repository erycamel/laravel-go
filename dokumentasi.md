laravel make:migration create_tasks_table --create=tasks

curl -si http://127.0.0.1:8000/api/tasks -H "Accept: application/json"

go test ./tests/feature -v -count=1

GRANT ALL PRIVILEGES ON `profas\_test\_%`.* TO 'admin'@'%';
FLUSH PRIVILEGES;

curl -si -X POST http://127.0.0.1:8000/api/tasks \
   -H "Accept: application/json"  \
   -H "Content-Type: application/json"  \
   -d '{"title":"Write lesson four"}'
   
curl -si -X POST http://127.0.0.1:8000/api/tasks -d '{}'

# 5. Laravel for Go Lesson 5: API Token Authentication (Bearer)
## Url: https://youtu.be/lkYpEAYUkOE?si=vrp0qxl5_yaI85qO

laravel make:migration add_api_token_to_users_table --create=users
laravel migrate
laravel route:list

go test ./tests/feature -v -count=1

curl -si http://127.0.0.1:8000/api/me -H 'Authorization: Bearer secret-token'