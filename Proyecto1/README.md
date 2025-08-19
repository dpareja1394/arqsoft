# Proyecto 1
Proyecto sobre un cinema, el microservicio que se va a trabajar es sobre las transacciones de lectura del usuario.

## Inicio
1. En la ruta ``DB/init/`` se encuentran los Scripts para crear Usuario y Base de Datos usando <b>Postgres</b> como SGDB.
2. En la ruta ``DB/inserts/`` se encuentran los Scripts para ejecutar los inserts después de haber creado el Usuario y la Base de Datos de Cinema.

## Microservicio en Go
1. El <b>Microservicio</b> <b><i>user-client-read-api-go</i></b> está construido en el Lenguaje de Programación Go. <br>
Para ejecutarlo, basta con instalar Go en la máquina, modificar la conexión a la base de datos en el archivo ``user-client-read-api-go/config/db.go`` y agregar los datos de conexión de su base de datos.
2. El comando de ejecución es 
```go
go run main.go
```
3. Los servicios tipo Get a consumir son:
```html
    http://localhost:8082/api/user-account
    http://localhost:8082/api/user-account/:user-id
    http://localhost:8082/api/user-account/email/:email
```
Recuerde que se puede hacer el consumo tipo <b>GET</b> utilizando herramientas como:
* Postman
* Insomnia
* El navegador de su preferencia (Chrome, Edge, Safari, Firefox, Brave…)