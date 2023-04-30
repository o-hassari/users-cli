# Documentation

## Table of content

1. [Architecture](#1-architecture-)
    * [Introduction](#introduction)
    * [Project structure](#project-structure)
2. [Environment](#2-environment-)
    * [Get dependencies](#get-dependencies)
    * [Default data](#default-data)
3. [Run project](#3-run-project-)
    * [Development mode](#development-mode)
    * [Using Docker containers](#using-docker-containers)
    * [Using Docker compose](#using-docker-compose)

## 1. Architecture :
### Introduction
This project define a cli app. It acts like a http client for the [users-rest-api](https://gitlab.com/sdv-project-golang/users-rest-api) project.
The package used for the development of the cli is ``cli``. The users-cli project use others packages as ``godotenv`` to manage envirenment variables, 
and ``viper`` for secrets management and storage on json format. The cli app defines a ``--help`` options as a manual and doc for usage of commands.

Commands and their flags are defined as bellow :

* `login`: connect the user, the server responds with an access token (expire after 1h from time of creation) and a refresh token (expire after 7h from time of creation) stored locally in ``secrets.json``. (*tokens are not encrypted*)
   * `--email`: user email address. (*required*)
   * `--password`: user password. (*required*)
* `refresh`: refresh the access token using the refresh token.
   * `--refresh_token`: refresh token string. (*required*)
* `logout`: delete a token. (*at least one token must be past to the command*)
   * `--access_token`: access token string to delete.
   * `--refresh_token`: refresh token string to delete.
* `users`: manage users resource.
   * `list`: list all users.
   * `get`: get a user.
      * `--user_id`: the id of user to get. (*required*)
   * `create`: create a new user.
      * `--name`: name to set for new user. 
      * `--email`: email to set for new user. (*email must be unique*)
      * `--password`: password to set for new user.
      * `--roles`: a list of roles ids to set for new user, roles can be empty. Usage : --roles 1,2 or --roles 1 -roles 2.
      * `--groups`: a list of groups ids to set for new user, groups can be empty. Usage : --groups 1,2 or --groups 1 -roles 2.
   * `update`: update a user.
      * `--user_id`: the id of user to update. (*required*)
      * `--name`: new name to set for the user.
      * `--email`: new email to set for the user.
      * `--password`: new password to set for the user.
      * `--roles`: a list of roles ids to set for user when updating, roles can be empty. Usage : --roles 1,2 or --roles 1 -roles 2.
      * `--groups`: a list of groups ids to set for user when updating, groups can be empty. Usage : --groups 1,2 or --groups 1 -groups 2.
   * `delete`: delete a user.
      * `--user_id`: the id of user to delete. (*required*)
* `roles`: manage roles resource.
   * `list`: list all roles.
   * `get`: get a role.
      * `--role_id`: the id of role to get. (*required*)
   * `create`: create a new role.
      * `--name`: name to set for new role. (*name must be unique*)
      * `--description`: description to set for new group.
   * `update`: update a role.
      * `--role_id`: the id of role to update. (*required*)
      * `--name`: new name to set for the role.
      * `--description`: new description to set for the role.
   * `delete`: delete a role.
      * `--role_id`: the id of role to delete. (*required*)
* `groups`: manage groups resource.
   * `list`: list all groups.
   * `get`: get a group.
      * `--group_id`: the id of group to get. (*required*)
   * `create`: create a new group.
      * `--name`: name to set for new group. (*name must be unique*)
      * `--parent_group_id`: parent_group_id to set for new group. It can be nil.
   * `update`: update a group.
      * `--group_id`: the id of group to update. (*required*)
      * `--name`: new name to set for the group.
   * `delete`: delete a group. It will clear relation between children and group we are deleting before delete the group specified.
      * `--role_id`: the id of group to delete. (*required*)


### Project structure
```text
users-cli/
├── cmd/ (define all the cli commands flags and app cli logic)
│   ├── root.go (define app cli where commands will be added)
│   ├── auth.go (define the login, refresh and logout commands, and flags)
│   ├── group.go (define the groups command, it subcommands and their flags)
│   ├── role.go (define the roles command, it subcommands and their flags)
│   └── user.go (define the users command, it subcommands and their flags)
├── pkg/ (this package has all the business logic from the configuration of the cli, secrets storage to the http client)
│   ├── config/ (define configuration logic and secrets 'tokens' storage)
│   │   ├── config.go
│   │   └── secrets.go
│   └── http/ (define the CRUD client form every command in cmd package)
│       ├── auth.go
│       ├── groups.go
│       ├── roles.go
│       ├── users.go
│       └── secrets.go
├── Makefile
└── main.go
```

## 2. Environment :
### Get dependencies

```bash
go get 
```

Optional :
```bash
go mod vendor
```

### Default data:
For Now database contains a default user for login purposes: (password=root)
````json
    {
        "id": "13",
        "name": "root",
        "email": "root@example.com",
        "roles": [
            {
                "id": "6",
                "name": "admin",
                "description": "Admin role"
            }
        ]
    }
````

## 3. Run project :

### Development mode

Check server users rest api is running with this configuration set on this .env file :

```dotenv
API_SERVER_ADDRESS=localhost
API_SERVER_PORT=3000
```

The next table explain in details environment variables :

| Env Variable       | Description                               |
|--------------------|-------------------------------------------|
| API_SERVER_ADDRESS | the address of the server.                |
| API_SERVER_PORT    | the port on which server is listening on. |

Now you can run the cli after these steps. Try to log in using default user :
```bash
go run main.go login --email root@example.com -password root
```

If every thing worked as expected, you must get this output on the terminal :
````text
successfully logged in and tokens were successfully added to the configuration file: /path/where/repo/cloned/users-cli/secrets.json
tokens :
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2ODI4NjU5NDEsInJvbGUiOiJhZG1pbiIsInN1YiI6MX0.Am32LzCNQbNrOO9vbJoEEiEqvp0z2Ab6HH8qMDPs0A0",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2ODI4ODc1NDEsInN1YiI6MX0.G1c_pgc75fUJeCzj9aOjliHLZ47CweYLUJdkH52i18g"
}
````
**NB : If users rest api is running on a container or a compose stack, check sections [Using Docker containers](#using-docker-containers), [Using Docker compose](#using-docker-compose)**

Now tokens are stored in the working directory in [secrets.json](secrets.json) file. When trying to refresh access token, only ``access_token`` will be updated.
When logout command is used with a token option, the token which to option refer to will be set to empty string.
````bash
go run main.go refresh --refresh_token "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2ODI4ODc1NDEsInN1YiI6MX0.G1c_pgc75fUJeCzj9aOjliHLZ47CweYLUJdkH52i18g"
````
**NB : you must replace access_token with the one gathered when logged in**

This will output :
````text
access token successfully refreshed and added to the configuration file: D:\Study\SUP_DE_VINCI\Golang\projet\users-cli\secrets.json
token :
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2ODI4NjY4NDUsInJvbGUiOiJhZG1pbiIsInN1YiI6MX0.5H5gjZSgR4n_m94kbndmApAGhTFx8I3aVb0SlOdg5AU"
}
````

The content of ``secrets.json`` will be :
````json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2ODI4NjY4NDUsInJvbGUiOiJhZG1pbiIsInN1YiI6MX0.5H5gjZSgR4n_m94kbndmApAGhTFx8I3aVb0SlOdg5AU",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2ODI4ODc1NDEsInN1YiI6MX0.G1c_pgc75fUJeCzj9aOjliHLZ47CweYLUJdkH52i18g"
}
````

To list user with id=1, when listing, updating or deleting with id, user_id option is required. You can define alias for ``--user_id -> --id`` using cli fields on struct Command,
but we didn't define alias for our options in this cli project :
````bash
go run main.go users get --user_id 1
````

Output for users, groups, roles commands will be json string to simplify usage and filter using ``jq`` command :
````json
{
  "id": "1",
  "name": "root",
  "email": "root@example.com",
  "roles": [
    {
      "id": "1",
      "name": "admin",
      "description": "Admin role"
    }
  ],
  "groups": []
}
````

We will now create a role ``dev`` and update root user to have ``admin`` and ``dev`` roles. You can apply same logic for groups command.

Let's create the role :
````bash
go run main.go roles create --name dev --description="Dev role"
````

This will output :
````json
{
  "id": "4",
  "name": "dev",
  "description": "Dev role"
}
````
**NB : all command has a definition and usage description accessible using ``--help.``**

Now update root user :
````bash
go run main.go users update --user_id 1 --roles 1,4
````
Or:
````bash
go run main.go users update --user_id 1 --roles 1 -roles 4
````
Output :
````json
{
  "id": "1",
  "name": "root",
  "email": "root@example.com",
  "roles": [
    {
      "id": "1",
      "name": "admin",
      "description": "Admin role"
    },
    {
      "id": "4",
      "name": "dev",
      "description": "Dev role"
    }
  ],
  "groups": []
}

````

Next, we're going to delete the dev role :
````bash
go run main.go roles delete --role_id 4 
````
Output:
````text
role with id=4 was successfully deleted
````

### Using Docker containers
You can build a cli app image by running the command bellow :
```bash
docker build -t gitlab.com/sdv-project-golang/users-cli .
```
Or use make command for the same action above :
```bash
make image
```
**Must set up correctly the env file before building or use ``-e`` while using ``docker run``**

To run the cli on a container, you must be sure that server api, and postgres are already running as described in [Using Docker containers](https://gitlab.com/sdv-project-golang/users-rest-api/-/blob/main/Intro.md#using-docker-containers) section doc
of users-rest-api project, and the network to make containers communicate by their names is already defined as bellow : **(Must set up users-rest-api project containers before trying cli)**
```bash
docker network create --attachable bridge_api_containers
```

If every thing described above is functional, you can run the container :
```bash
docker run -it --rm --network="bridge_api_containers" -e API_SERVER_ADDRESS=server -v "/path/local_machine/were_is/secrets.json:/secrets.json" --name users-cli gitlab.com/sdv-project-golang/users-cli:latest login --email root@example.com -password root
```
Output:
````text
successfully logged in and tokens were successfully added to the configuration file: /secrets.json
tokens :
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2ODI4Njk4MTUsInJvbGUiOiJhZG1pbiIsInN1YiI6MX0.l-ksGTrhsWM8i26YLgUdMnu7oTFBebm3QdvKv7_641k",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2ODI4OTE0MTUsInN1YiI6MX0.ggZCfmrJOJFIfzR9e-uns8RYQ_pyy9fHbrjWXgyMMT4"
}
````
**NB : secrets now are stored in the ``secrets.json`` file on the working directory.**

If users-rest-api is running with a compose stack :
```bash
docker run -it --rm --network="bridge_api" -e API_SERVER_ADDRESS=users_api -v "/path/local_machine/were_is/secrets.json:/secrets.json"--name users-cli gitlab.com/sdv-project-golang/users-cli:latest login --email root@example.com -password root
```

### Using Docker compose
This part is coupled with users-rest-api project. To make compose stack communicate with users-rest-api from users-cli project,
you must create a network as shown if not already done in users-rest-api project :
```bash
docker network create --attachable bridge_api
```

This project define a ``docker-compose.yml`` file. It's use ``.env.prod`` env file to make containers created by compose communicate by their names.
```bash
docker compose up -d
```
Or to rebuild the container :
````bash
docker-compose up --detach --build
````

You can override env variables in docker compose file :
````yaml
    env_file:
      - .env.prod
    environment:
       - API_SERVER_ADDRESS=$API_SERVER_ADDRESS
       - API_SERVER_PORT=$API_SERVER_PORT
   #volumes:
   #      - "D:/Study/SUP_DE_VINCI/Golang/projet/users-cli/secrets.json:/secrets.json"
````

**Better Follow this syntax after compose up to override env vars with wanted volume or server address :**
````bash
docker compose run --rm -e API_SERVER_ADDRESS=users_api -v D:/Study/SUP_DE_VINCI/Golang/projet/users-cli/secrets.json:/secrets.json users_cli login --email root@example.com -password root
````
**NB : for -v option, if volume to mount is in a Windows machine must use Windows terminal cmd, other-ways the docker daemon on WSL will not find directory.** 

Output:
````text
successfully logged in and tokens were successfully added to the configuration file: /secrets.json
tokens :
{
"access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2ODI4NzMzNDksInJvbGUiOiJhZG1pbjp0ZXN0OiIsInN1YiI6MX0.uBWDoTnK2rDEkjbxtyU3WywDqVJz0L8j7-ilAlIleKc",
"refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2ODI4OTQ5NDksInN1YiI6MX0.nLEWjDyQwcIf3IWJlLe28fOj1uftBxM0SN0i5Zcy4bA"
}
````

We can also do something like listing users as below :
````bash
docker compose run --rm -e API_SERVER_ADDRESS=users_api -v D:/Study/SUP_DE_VINCI/Golang/projet/users-cli/secrets.json:/secrets.json users_cli users list
````

Output :
````json
[
  {
    "id": "1",
    "name": "root",
    "email": "root@example.com",
    "roles": [
      {
        "id": "1",
        "name": "admin",
        "description": "Admin role"
      },
      {
        "id": "2",
        "name": "test",
        "description": "test role"
      },
      {
        "id": "50",
        "name": "",
        "description": ""
      }
    ],
    "groups": []
  }
]
````