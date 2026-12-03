import type { ActivityDiaryFormData } from './ActivityDiaryContext';

export const MAX_ACTIVITY_NAME_LENGTH = 200;
export const MAX_ACTIVITY_DESCRIPTION_LENGTH = 256;

const countCharacters = (text: string): number => Array.from(text).length;

export const findActivityFormErrorKey = (form: ActivityDiaryFormData): string | undefined => {
    const trimmedName = form.name.trim();
    if (trimmedName === '') return 'ACTIVITY_NAME_EMPTY_ERROR';
    if (countCharacters(trimmedName) > MAX_ACTIVITY_NAME_LENGTH) return 'ACTIVITY_NAME_MAX_ERROR';
    if (countCharacters(form.description ?? '') > MAX_ACTIVITY_DESCRIPTION_LENGTH) {
        return 'ACTIVITY_DESCRIPTION_MAX_ERROR';
    }
    return undefined;
};
