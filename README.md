Приложение todo служит для создания и отслеживания задач

## Основыные функции:
- Создание задачи
- Указание правила повторения для задачи (на указанное число дней, ежегодное повторение)
- Добовления комментраия к задаче
- Редактирование задачи
- Удаление задачи
- Авторизация в приложении по паролю 

## Список выполненных задач со звездочкой*:
- возможность определять путь к файлу базы данных через переменную окружения TODO_DBFILE
- Аутентификация
- Создание докер-образа

## Инструкция по запуску кода локально:
go run main.go

После запуска открыть: http://localhost:7540

## Инструкция по запуску тестов:
var Port = 7540
var DBFile = "../scheduler.db"
var FullNextDate = false
var Search = false
var Token = `eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJoYXNoIjoiNTk5NDQ3MWFiYjAxMTEyYWZjYzE4MTU5ZjZjYzc0YjRmNTExYjk5ODA2ZGE1OWIzY2FmNWE5YzE3M2NhY2ZjNSJ9.xAQ0IgKNsr5VJV6JpYxF-j-sWSjGRAJ3_uspsxRra_M`

## Инструкция по сборке и запуску проекта через докер:
docker build -t todo .
docker run -d -p 7540:7540 --env-file .env -v "//$(pwd)/data:/app/data" todo

После запуска открыть: http://localhost:7540
