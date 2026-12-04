export const withoutFieldError = <Field extends string>(
    fieldErrors: Partial<Record<Field, string>>,
    editedField: string
): Partial<Record<Field, string>> => {
    const remainingErrors = { ...fieldErrors };
    delete remainingErrors[editedField as Field];
    return remainingErrors;
};
