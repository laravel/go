---
name: strict-singularization
description: Use when a Laravel Go project declares strict_inflection: true and you need a singular name for a resource route's member parameter. Calls the framework's str.Singular and verifies the mapping with a round-trip check instead of writing singular rules yourself.
---

# Strict Singularization

Active **only** when the project declares `strict_inflection: true` in
`AGENTS.md` (or a project-local `.agents/rules` file). When inactive, use the
framework default and emit nothing extra.

## Principle

Do not write your own singular rules. `go.laravel.com/str` provides `Singular`,
backed by the same mature English inflection library used for `Plural`. Calling
it is what keeps the result deterministic and consistent with the framework.

Your job is not to invent forms. It is to call the framework function, check
that the mapping is reversible, and flag the rare cases where it is not.

## Where this direction applies

**Resource route member parameter** — the default is the singularized route
name with hyphens replaced by underscores (`blog-posts` → `blog_post`).

This is the only place the framework derives a singular name. Struct, file, and
directory names use `str.Snake` / `str.Studly` and are out of scope.

## Input contract

1. The input is the resource collection name passed to `rt.Resource`, e.g.
   `blog-posts`.
2. Default parameter = `strings.ReplaceAll(str.Singular(name), "-", "_")`.
3. Only the last token is inflected (`blog-posts` → `blog_post`).

## Round-trip verification

For a collection name `p`, let `x = str.Singular(p)`. The mapping is sound only
if `str.Plural(x) == p`.

- If it holds, use `x` as the member parameter.
- If it fails, **stop**. Do not guess a singular, do not apply a fallback rule,
  and do not set `Resource.Parameter`. Mark the name for a human decision.

This is why the strict mode never resolves a linguistic ambiguity on its own.

## Emitting an override

Emit an override only when the project's word list explicitly assigns a singular
that differs from `str.Singular`'s output. The override sets the parameter
explicitly so the framework default is not used.

```go
// Collection "sheeps" — str.Singular("sheeps") returns "sheep";
// the project's word list assigns "sheep" as the member parameter.
rt.Resource("sheeps", routing.Resource{
    Parameter: "sheep",
    // ...handlers
})
```

If the default already matches, omit `Parameter` entirely.

## AI behavior checklist

- [ ] Active only if `strict_inflection: true` is declared; otherwise emit nothing
- [ ] Call `str.Singular`; never write or apply your own singular rules
- [ ] Replace hyphens with underscores after singularizing
- [ ] Verify `str.Plural(str.Singular(p)) == p`; on failure stop and flag for a human
- [ ] Emit `Parameter` only for an explicit word-list entry that differs from the default
- [ ] Every emitted parameter MUST be snake_case

## References

- `go.laravel.com/str` docs: https://laravel.com/go/docs/strings
- Laravel Go docs: https://laravel.com/go/docs/
