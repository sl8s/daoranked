## QA

- Coming Soon ([./qa/website_v0_0_1.md](./qa/website_v0_0_1.md))

## UI design

- [Figma](https://www.figma.com/design/OOxjBbj8vZO4s4uLKcoTj8/daoranked?node-id=7-46&t=i7gXr7K4OzrBW8gh-1)

## Github commits

- {type_commit}({path_to_file_or_directory}): {message}. Example: refactoring(./general/models/example.go): Added global variables 'name', 'age'

### When creating a source code file

- feature({path_to_file_or_directory}): {message}

### When modifying the source code in files

- refactoring({path_to_file_or_directory}): {message}

### When fixing an errors or bugs in the source code within files

- fix({path_to_file_or_directory}): {message}

### When creating or modifying any file that is not a source code file or a .md file

- chore({path_to_file_or_directory}): {message}

### When creating or modifying a file that is an .md file

- documentation({path_to_file_or_directory}): {message}

## Github pull requests

- {current_date} - {github_author}. Example: 29 November 2026 - sl8s

## Architectural design pattern

- [SMV](https://github.com/sl8s/smv)

### ./general/models

[./general/models](./general/models)

- High Couplings: [./general/utilities](#./general/utilities)
- Low Couplings: [./general/services](#./general/services)
- Notes:
1) `Repositories` high couplings external `model/models` but cannot create, return, or send to `services`. Exception: If external `model/models` does not have `repository` and is a field in `model` then in `repositories` of these `model/models` can create, or send to `services`
2) `Model` high couplings external `model/models`, but cannot create, return, and does not have field. Exception: If external `model/models` does not have `repository` then in `model` can create, return, and have field external `model/models`
3) Only `repositories` low couplings `services`

### ./general/services

[./general/services](./general/services)

- High Couplings: -
- Low Couplings: -
- Notes:
1) Need use a single, universal mock `service` is needed for unit tests in the `repositories`.
2) Only the [sl8s](https://github.com/sl8s) has the authority to refactor the `service`

### ./general/utilities

[./general/utilities](./general/utilities)

- High Couplings: -
- Low Couplings: -
- Notes: `Utilities` don't high or low couplings external `utilities`

### ./website/main

[./website/main](./website/main)

- High Couplings: [./website/services](#./website/services)
- Low Couplings: -
- Notes: `Main` don't high or low couplings external `main`

### ./website/services

[./website/services](./website/services)

- High Couplings: [./general/services](#./general/services), [./general/utilities](#./general/utilities)
- Low Couplings: -
- Notes:
1) Need use a single, universal `service` rather than a multitude of specialized ones.
2) Only the [sl8s](https://github.com/sl8s) has the authority to refactor the `service`

### ./website/views

[./website/views](./website/views)

- High Couplings: [./general/models](#./general/models), [./general/utilities](#./general/utilities), [./website/services](#./website/services)
- Low Couplings: -
- Notes: `Views` don't high or low couplings external `views`
