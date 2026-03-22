## v0.4.0 (2026-03-22)

### Feat

- **storage**: implemented a set of CRUD operations to manage tags separately from links

### Fix

- **scrapper-service**: added cleanLink

### Refactor

- **context**: propagated the context

## v0.3.0 (2026-03-21)

### Feat

- **storage**: add orm storage
- **scrapper-service**: update service
- **storage**: add package srgerror
- **config**: add storage to config
- **di**: add global context
- **storage**: add rawsql storage

### Fix

- **di**: storage provider has changed

### Refactor

- **scrapper-client**: removed unnecessary dependencies
- **bot-client**: rename field
- **di**: удалил закомментированный код

## v0.2.0 (2026-03-08)

### Feat

- **config**: change struct
- **bot.client**: add *http.Client
- **srapper.client**: add *http.Client
- **grpc**: implemented grpc client and server
- **config**: added structures and changed config
- **bot**: wrote server and bot
- **telegram**: wrote an fsm for the bot
- **grpc**: generated grpc from proto
- **domain**: add links structs
- **storage**: added new func
- **scheduler**: Wrote a working basis
- **client**: add github and stackoverflow

### Fix

- **error**: fixed error handling
- **mod**: added dependencies
- **di**: update di
- **config**: added new structures

### Refactor

- **di**: change config

## v0.1.0 (2026-03-04)

### Feat

- **scrapper**: created a basis of the scrapper service
- **openapi**: generate openapi server and client
- **bot**: wrote a wrapper for bot
- **di**: add di
- **config**: add config
- **log**: add logger
- **build**: add build system, development tools and project configuration

### Fix

- **config**: add defaultConfigPath
- **bot**: change timeout

### Refactor

- **review**: added commands to the Taskfile, added an example with a module.go file for the package, changed the path for the logger, and added the /start command to /help
- **project-structure**: moved "config", "logger" and "bot" to infrastructure. Renamed "bot" to "telegram". Moved "workerpool" to pkg
- **project-structure**: moved the "logger" and "config" folders to domain
