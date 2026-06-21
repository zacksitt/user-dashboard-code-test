export const XSS_PATTERN =
  /(<\s*\/?\s*script|javascript\s*:|on\w+\s*=|<\s*iframe|data\s*:\s*text\/html|[<>])/i;

export const SQL_KEYWORD_PATTERN =
  /\b(select|insert|update|delete|drop|truncate|union|alter|create|exec|execute|from|where|join|into|grant|revoke)\b/i;

export const SQL_CLASSIC_PATTERN =
  /('(\s*or\s*')|(\bor\b\s+\d+\s*=\s*\d+)|;\s*(drop|delete|truncate|update|insert|select|union)\b|union\s+(all\s+)?select|--\s|\/\*)/i;

export const SQL_NAME_PATTERN = /(\*|;|\b\w+\.\w+\b)/;

function rejectUnsafeText(
  value: string | undefined,
  message: string,
  options: { nameField?: boolean } = {},
) {
  if (!value) return Promise.resolve();
  if (
    XSS_PATTERN.test(value) ||
    SQL_KEYWORD_PATTERN.test(value) ||
    SQL_CLASSIC_PATTERN.test(value) ||
    (options.nameField && SQL_NAME_PATTERN.test(value))
  ) {
    return Promise.reject(new Error(message));
  }
  return Promise.resolve();
}

export const nameRules = [
  { required: true, message: 'Name is required' },
  { min: 1, max: 100, message: 'Name must be between 1 and 100 characters' },
  {
    validator: (_: unknown, value: string) =>
      rejectUnsafeText(value, 'Name contains invalid characters', { nameField: true }),
  },
];

export const emailRules = [
  { required: true, message: 'Email is required' },
  { type: 'email' as const, message: 'Enter a valid email address' },
  { min: 3, max: 100, message: 'Email must be between 3 and 100 characters' },
  {
    validator: (_: unknown, value: string) =>
      rejectUnsafeText(value, 'Email contains invalid characters'),
  },
];

export const passwordRules = [
  { required: true, message: 'Password is required' },
  { min: 8, message: 'Password must be at least 8 characters' },
  {
    validator: (_: unknown, value: string) =>
      rejectUnsafeText(value, 'Password contains invalid characters'),
  },
];

export const loginPasswordRules = [
  { required: true, message: 'Password is required' },
  {
    validator: (_: unknown, value: string) =>
      rejectUnsafeText(value, 'Password contains invalid characters'),
  },
];

export const optionalPasswordRules = [
  { min: 8, message: 'Password must be at least 8 characters' },
  {
    validator: (_: unknown, value: string) =>
      value ? rejectUnsafeText(value, 'Password contains invalid characters') : Promise.resolve(),
  },
];

export function normalizeName(value: string) {
  return value
    .trim()
    .replace(/[\x00-\x1F\x7F]/g, '')
    .replace(/\s+/g, ' ');
}

export function normalizeEmail(value: string) {
  return value.trim().toLowerCase();
}
