# Installing the Laravel CLI
```bash
curl -fsSL https://laravel.com/install.sh | sh
laravel --version
```
# You can start your local development using:                                                                                    
  1. cd laravel-go                                               
  2. laravel migrate                                             
  3. laravel dev                                                 
# New to Laravel? Check out the documentation:                   
  https://laravel.com/go/doc


```bash
go test ./tests/feature -v -count=1
go test ./tests/feature -v
curl -si http://127.0.0.1:8000/api/hello
curl -si http://127.0.0.1:8000/api/greet/Ery
curl -si http://127.0.0.1:8000/api/nope -H "Accept: application/json"
```

# Laravel for Go Lesson 3: Models and Migrations with Postgres
```bash
laravel make:migration create_tasks_table --create=tasks
laravel migrate
laravel migrate:status
curl -si http://127.0.0.1:8000/api/tasks -H "Accept: application/json"


GRANT ALL PRIVILEGES ON `profas\_test\_%`.* TO 'admin'@'%';
FLUSH PRIVILEGES;

curl -si -X POST http://127.0.0.1:8000/api/tasks \
   -H "Accept: application/json"  \
   -H "Content-Type: application/json"  \
   -d '{"title":"Write lesson four"}'
   
curl -si -X POST http://127.0.0.1:8000/api/tasks -d '{}'
```

# 5. Laravel for Go Lesson 5: API Token Authentication (Bearer)
## Url: https://youtu.be/lkYpEAYUkOE?si=vrp0qxl5_yaI85qO
```bash
laravel make:migration add_api_token_to_users_table --create=users
laravel migrate
laravel db:seed
laravel route:list

go test ./tests/feature -v -count=1

curl -si http://127.0.0.1:8000/api/me -H 'Authorization: Bearer password'

curl -si  http://127.0.0.1:8000/api/me \
   -H "Accept: application/json"  \
   -H 'Authorization: Bearer password'  
```

# Laravel for Go Lesson 6: Tests, Build and Health Check
## Url: https://youtu.be/kB0DZY2SOHo?si=SBnvh0ypxzmdjg37
```bash
go test ./tests/feature -v -count=1
go test ./... -race -count=1
go vet ./... && gofmt -l .
npm run build
go build -o app .
ls -lh app
```

### copy app to server and run
```bash
./app migrate:status
curl -si http://127.0.0.1:8000/up
```

```bash
laravel make:migration create_item_table
laravel migrate
laravel migrate:status
laravel route:list
```

```bash
laravel make:model Post

```