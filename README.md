<p align="center"><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>

## About Laravel

Laravel for Go is a full-stack web framework built for ambitious applications. We believe building software should be a productive, rewarding experience from day one. Laravel gives you everything you need out of the box by handling the foundational pieces of modern web development, such as:

- [Simple, fast routing engine](https://laravel.com/go/docs/routing).
- Expressive [request validation](https://laravel.com/go/docs/validation).
- Multiple back-ends for [session](https://laravel.com/go/docs/session) and [cache](https://laravel.com/go/docs/cache) storage.
- Expressive, intuitive [database ORM](https://laravel.com/go/docs/models).
- Database agnostic [schema migrations](https://laravel.com/go/docs/migrations).
- [Robust background job processing](https://laravel.com/go/docs/queues).
- [Concurrent task management](https://laravel.com/go/docs/tasks).
- [Durable, fault-tolerant workflows](https://laravel.com/go/docs/workflows).
- [Real-time event broadcasting](https://laravel.com/go/docs/broadcasting).
- Modern full-stack frontend integration with [Inertia](https://laravel.com/go/docs/inertia).

Laravel is accessible, powerful, and provides tools required for large, robust applications.

## Learning Laravel

Laravel for Go has extensive and thorough [documentation](https://laravel.com/go/docs), making it a breeze to get started with the framework. If you're new to Laravel for Go, start with the [installation guide](https://laravel.com/go/docs/installation).

## Application Artisan Shortcuts

Laravel for Go ships many built-in console commands (`migrate`, `migrate:fresh`, `db:seed`, `make:migration`, and more). This application also adds familiar Artisan-style shortcuts that the framework leaves intentionally forward-only or unscaffolded:

### Database

```shell
laravel migrate:rollback          # Undo the last migration batch
laravel migrate:rollback --step=1 # Undo the last N migrations
laravel migrate:reset             # Undo every migration that has run
laravel migrate:refresh           # Reset, then re-run all migrations
laravel migrate:refresh --seed    # Refresh, then run seeders
laravel db:wipe                   # Drop all tables, views, and types
```

Pass `--force` in production to skip the confirmation prompt, and `--database=name` to target a named connection.

Migrations in this app register optional `Down` functions alongside `Up`. Register new ones in `database/migrations/migrations.go` with both directions so rollback, reset, and refresh can reverse them safely.

### Generators

```shell
laravel make:model Post       # models/post.go
laravel make:handler posts    # Inertia CRUD handlers under handlers/posts/
laravel make:request posts    # Store/Update request structs + validation rules
laravel make:resource posts   # JSON response DTO (API resource)
laravel make:api posts        # Full API stack: requests → validation → handlers → resource
laravel make:seeder Posts     # database/seeders/posts.go
laravel make:factory Post     # database/factories/post.go
```

`make:api` follows the usual Laravel for Go flow: typed request structs with `Rules()`, lean handlers that call `r.Validate[...]()` and return `web.JSON(...)` through a response resource. Wire `route.Resource(...)` into `routes/api.go` (or `routes/web.go` for Inertia handlers), and register seeders in `database/seeders/seeders.go`.

List every available command with:

```shell
laravel list
```

## Code of Conduct

In order to ensure that the Laravel community is welcoming to all, please review and abide by the [Code of Conduct](https://laravel.com/docs/contributions#code-of-conduct).

## Security Vulnerabilities

If you discover a security vulnerability within Laravel, please send an e-mail to Taylor Otwell via [taylor@laravel.com](mailto:taylor@laravel.com). All security vulnerabilities will be promptly addressed.

## License

Laravel for Go is open-sourced software licensed under the [MIT license](https://opensource.org/licenses/MIT).
