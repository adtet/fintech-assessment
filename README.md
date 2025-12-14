# Middle BE Assessment

Build The API Using Golang Fiber.

## Installation

Use Docker to getting started [docker](https://www.docker.com/products/docker-desktop/) to install.

```bash
docker -v
```

## Step

Init the .env file in the root project and set the value

```bash
cp .env.example .env
```

Init the conf.env in service gateway and test folder and set the value

```bash
cp conf.env.example conf.env
```
Init the conf.env in service core

```bash
cp conf.env.example conf.env
```

Build the project

```bash
docker-compose up -d --build
```

## Contributing

Pull requests are welcome. For major changes, please open an issue first
to discuss what you would like to change.

Please make sure to update tests as appropriate.
