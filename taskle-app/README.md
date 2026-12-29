# Taskle App

Flutter client for the Taskle backend (JWT auth, private task CRUD, settings). Auth, tasks, and settings live in separate feature modules with MVVM-style view models (`abstract interface` + `*Impl` extending `StateManagement`). Auth is split into Login, Register, and Session view models; repositories call the REST API at **`http://localhost:5062/api/v1`**. No MobX; flat models under `features/*/models/` with `StatePattern` and `ResultPattern`.

## Structure

```mermaid
flowchart TB
  Routes --> AuthRoutes
  Routes --> TaskRoutes
  Routes --> SettingRoutes
  subgraph auth [auth]
    AuthRoutes --> LoginViewModel
    AuthRoutes --> RegisterViewModel
    AuthRoutes --> AuthSessionViewModel
    LoginViewModel --> AuthRepository
    RegisterViewModel --> AuthRepository
    AuthSessionViewModel --> AuthRepository
  end
  subgraph tasks [tasks]
    TaskRoutes --> TaskViewModel
    TaskViewModel --> TaskRepository
  end
  subgraph settings [settings]
    SettingRoutes --> SettingViewModel
    SettingViewModel --> SettingRepository
  end
  AuthRepository --> HttpService
  TaskRepository --> HttpService
  SettingRepository --> StorageService
  HttpService --> TaskleApi[Taskle API :5062]
```

## Stack

| Technology | Version |
|------------|---------|
| Dart SDK | ^3.14.4 |
| connectivity_plus | ^7.1.1 |
| cupertino_icons | ^2.0.0 |
| dio | ^5.11.1 |
| get_it | ^9.3.0 |
| go_router | ^18.0.2 |
| shared_preferences | ^2.5.6 |
| sqflite | ^2.4.4+1 |
| sqflite_common_ffi | ^2.4.3 |
| path | ^1.9.1 |
| url_launcher | ^6.3.3 |
| material_ui | ^1.13.0 |
| flutter_lints | ^6.0.0 |
| mocktail | ^1.0.4 |
| Gradle | 9.9.4 |
| Android Gradle Plugin | 9.3.1 |
| Kotlin | 2.4.20 |
| NDK | 28.2.13676358 |
| compileSdk / targetSdk | 36 |
| minSdk | 29 |
| JVM | 25 |
| iOS Deployment Target | 15.0 |
| Swift | 5.0 |

## Architecture

```
src/
    ├── common/
    │   ├── constants/
    │   ├── dependency_injectors/
    │   ├── extensions/
    │   ├── patterns/
    │   ├── routes/
    │   ├── services/
    │   ├── state_management/
    │   └── widgets/
    └── features/
        ├── auth/
        ├── tasks/
        └── settings/
```

## Settings

- Dark theme persisted in `SharedPreferences`
- About screen
- Settings icon on tasks AppBar

## Coverage

```
flutter test --coverage

genhtml coverage/lcov.info -o coverage/html

open coverage/html/index.html
```

## ScreenShots

| Image 1 | Image 2 | Image 3 |
|----------|----------|----------|
| ![App Screenshot](assets/screenshots/screen-1.png) | ![App Screenshot](assets/screenshots/screen-2.png) | ![App Screenshot](assets/screenshots/screen-3.png) |

## Commits

```
git add . && git commit -m ":rocket: Initial commit." && git push
git add . && git commit -m ":building_construction: Added initial project architecture." && git push
git add . && git commit -m ":memo: Updated project documentation." && git push
```

## License

[MIT License](https://opensource.org/licenses/MIT)

Copyright (c) 2026 William Franco.
