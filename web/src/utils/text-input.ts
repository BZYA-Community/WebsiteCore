const unsafeDirection = /[\p{Bidi_Control}\u206A-\u206F]/u;
const visibleCharacter = /[\p{L}\p{N}\p{P}\p{S}]/u;
const invisibleCharacter = /[\p{Default_Ignorable_Code_Point}\u2800]/u;
const singleLineControl = /[\p{Cc}\u2028\u2029]/u;
const onlyWhitespace = /^\p{White_Space}*$/u;

export function hasUnsafeTextFormat(value: string): boolean {
  return value.includes('\0') || unsafeDirection.test(value);
}

// Match the server's text validation without rewriting the submitted content.
export function textInputError(value: string): string | undefined {
  if (hasUnsafeTextFormat(value)) return 'errors.codes.E30029';
  for (const character of value) {
    if (visibleCharacter.test(character) && !invisibleCharacter.test(character)) return;
  }
  return 'errors.codes.E30016';
}

export function nameInputError(value: string, optional = false): string | undefined {
  if (singleLineControl.test(value)) return 'errors.codes.E30029';
  if (optional && onlyWhitespace.test(value)) return;
  return textInputError(value);
}
