# users-cli

cmd -> where defining commands of cli

pkg -> dir where business logic is found

## Get the dependencies
```bash
go get 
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

## Docker
### To build image
```bash
docker build -t gitlab.com/sdv-project-golang/users-cli .
```
or 
```bash
make image
```
### To run cli from container

```bash
docker run -dit --rm --name users-cli gitlab.com/sdv-project-golang/users-cli:latest login --email root@example.com -password root
```


### Docker compose
docker compose run

docker network create --attachable bridge_api

```bash
docker run -it --network="bridge_api" --name users-cli gitlab.com/sdv-project-golang/users-cli:latest login --email root@example.com -password root

```