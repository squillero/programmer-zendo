<!--
Author: Giovanni Squillero <giovanni.squillero@polito.it>
Copyright © 2026 Giovanni Squillero / Politecnico di Torino
https://github.com/squillero/programmer-zendo
Free under certain conditions — see the license for details.
-->
# Python style

Break a rule only with a good reason AND a comment explaining it.

## Naming
- snake_case: modules, packages, functions, methods, parameters, variables (global, instance, local). PascalCase: classes, exceptions. UPPER_CASE: global constants.
- Variables: nouns. Functions: full sentences (`factors = factorize(formula)`). Predicates: `is_`/`has_`. Factories (return types) may be nouns (`percentage = safe_value(0, 100); val = percentage()`).
- Module-internal: `_foo`. No `__foo`, no `__foo__`.
- Trailing `_` only to avoid conflicts (`list_`).

## Code
- f-strings, not `.format()`/`%`.
- Quotes: `'...'` for constants (arguments, dict keys), `"..."` for user messages; if not possible, `"`.
- Logging: lazy %-args (`logging.warning("test: %r != %r", foo, bar)`); guard costly args with `isEnabledFor`.
- Define `__all__` in files that are collections of functions.
- `assert` only for internal consistency and correct method usage, never for unexpected events (optimized bytecode shouldn't spend time on these checks).
- Warning/error messages: problem, then `: ` correct alternative if applicable, then ` — ` hint when possible (`"TypeError: invalid type %s for %s: expected subclass of %s — did you instantiate the object adding extra '()'?"`).
- Avoid multiple statements per line.
- Annotate all functions (ref: typing.python.org, `typing` docs). Consider `ty` for type checking.
- Format with Ruff: line length ≤120, preserve quote style. Set options in `pyproject.toml`.
- Versions: PEP 440.

## Classes
- Private/protected: `_foo`; avoid mangling `__foo`.
- Properties: nouns. Methods: full sentences (`foo.factors = bar.factorize(baz.formula)`).
- No getters/setters: use properties. Parameterless → consider a property (`foo.first_bar`, not `foo.calculate_first_bar()`), but don't hide complexity: costly work → method (`number.get_prime_factors()`).
- Don't override `__repr__`.
- Abstract classes: inherit `ABC`; use `@abstractmethod`, with `@classmethod` stacked over it for class methods.
- `__slots__` only if really confident; then override `__getstate__`/`__setstate__`, placed first in class, before `__init__`.

## Comments and docstrings
- Wrap at 80 columns.
- English (American) for names, docstrings, comments. Formal over slang, wit over humor.
- NumPy docstring style.
- Docstring every function and class: purpose, plus enough to write calls and use classes. One line, or verbose when needed with a concise first line.
- Descriptive, not imperative (`"""Calculates the next Mersenne prime."""`).
- Classes: verbose class docstring (usage examples welcome), terse method docstrings. Public attributes/properties go in its `Attributes` section (even if PyCharm lacks support).
- Document `__init__` only if parameters aren't obvious. Don't document basic customizations (`__str__`, ...).
