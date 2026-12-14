---
name: strict-pluralization
description: Use when a Laravel Go project declares strict_inflection: true and you need a plural name for a model table or a polymorphic join table. Calls the framework's str.Plural and verifies the mapping with a round-trip check instead of writing plural rules yourself.
---

# Strict Pluralization

Active **only** when the project declares `strict_inflection: true` in
`AGENTS.md` (or a project-local `.agents/rules` file). When inactive, use the
framework default and emit nothing extra.

## Principle

Do not write your own plural rules. `go.laravel.com/str` provides `Plural`,
backed by a mature English inflection library (`blakeembrey/pluralize`, ported
to Go as `gertd/go-pluralize`) that has been in wide use for years. Calling it
is what keeps the result deterministic and consistent with the rest of the
framework.

Your job is not to invent forms. It is to call the framework function, check
that the mapping is reversible, and flag the rare cases where it is not.

## Where this direction applies

1. **Model table name** — default is `str.Plural(str.Snake(TypeName))`.
2. **Polymorphic join table** — the morph name is pluralized (`taggable` →
   `taggables`).

Struct, file, and directory names use `str.Snake` / `str.Studly` for case and
word boundaries only. They are out of scope unless the project defines its own
plural-directory convention.

## Input contract

1. `snakeName := str.Snake(identifier)`
2. Split on `_` and inflect only the **last token**
3. Rejoin with the prefix tokens unchanged

This matches the framework, which inflects only the final word of a compound
identifier (`BlogPost` → `blog_posts`).

## Round-trip verification

For a singular token `x`, let `p = str.Plural(x)`. The mapping is sound only if
`str.Singular(p) == x`.

- If it holds, use `p` as the plural form.
- If it fails, **stop**. Do not guess a plural, do not apply a fallback rule,
  and do not write a `TableName()` override. Mark the name for a human decision.

This check is the whole point of the strict mode: the agent never resolves a
linguistic ambiguity on its own.

## Emitting an override

Emit an override only when the project's word list explicitly assigns a plural
that differs from `str.Plural`'s output. Each such entry must record both forms
and pass the round-trip check above.

```go
// Sheep — str.Plural("sheep") returns "sheep" (same-form word).
// This project's list assigns "sheeps" for countable records.
func (Sheep) TableName() string { return "sheeps" }
```

If the default already matches, emit nothing.

## AI behavior checklist

- [ ] Active only if `strict_inflection: true` is declared; otherwise emit nothing
- [ ] Call `str.Plural`; never write or apply your own plural rules
- [ ] Inflect only the last token of the snake_case name
- [ ] Verify `str.Singular(str.Plural(x)) == x`; on failure stop and flag for a human
- [ ] Emit an override only for an explicit word-list entry that differs from the default
- [ ] Every emitted name MUST be snake_case

## References

- `go.laravel.com/str` docs: https://laravel.com/go/docs/strings
- Laravel Go docs: https://laravel.com/go/docs/
