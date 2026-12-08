import { act, renderHook } from '@testing-library/react';
import useSectionAutoSave from './useSectionAutoSave';
import { textInputDebounceMs } from './useSettingsAutoSave';

type SampleValues = {
    enabled: boolean;
    name: string;
    quantity: number;
};

const storedValues: SampleValues = { enabled: true, name: 'stored', quantity: 5 };
const fallbackErrorMessage = 'fallback error';
const knownFields = ['enabled', 'name', 'quantity'];

const isSampleFieldValueValid = (field: string, value: unknown): boolean =>
    field !== 'quantity' || (typeof value === 'number' && value > 0);

type HookOverrides = {
    storedValues?: SampleValues | null;
    saveValues?: jest.Mock;
};

const renderAutoSave = ({
    storedValues: overriddenStoredValues = storedValues,
    saveValues = jest.fn().mockResolvedValue(undefined),
}: HookOverrides = {}) => {
    const hook = renderHook(() =>
        useSectionAutoSave<SampleValues>({
            storedValues: overriddenStoredValues,
            saveValues,
            isFieldValueValid: isSampleFieldValueValid,
            knownFields,
            fallbackErrorMessage,
        })
    );
    return { ...hook, saveValues };
};

describe('components/settings/useSectionAutoSave', () => {
    beforeEach(() => {
        jest.useFakeTimers();
    });

    afterEach(() => {
        jest.useRealTimers();
    });

    it('saves an immediate change once with the stored values plus the change', async () => {
        const { result, saveValues } = renderAutoSave();

        await act(async () => {
            result.current.changeField('enabled', false);
        });

        expect(saveValues).toHaveBeenCalledTimes(1);
        expect(saveValues).toHaveBeenCalledWith({ ...storedValues, enabled: false });
        expect(result.current.saveStatus).toBe('saved');
    });

    it('saves a text change once after the debounce', async () => {
        const { result, saveValues } = renderAutoSave();

        act(() => {
            result.current.changeTextField('name', 'a');
            result.current.changeTextField('name', 'ab');
        });
        expect(saveValues).not.toHaveBeenCalled();
        expect(result.current.values?.name).toBe('ab');

        await act(async () => {
            jest.advanceTimersByTime(textInputDebounceMs);
        });

        expect(saveValues).toHaveBeenCalledTimes(1);
        expect(saveValues).toHaveBeenCalledWith({ ...storedValues, name: 'ab' });
    });

    it('flushes a pending text change on blur without waiting for the debounce', async () => {
        const { result, saveValues } = renderAutoSave();

        act(() => {
            result.current.changeTextField('name', 'typed');
        });
        await act(async () => {
            result.current.flushPendingValues();
        });

        expect(saveValues).toHaveBeenCalledTimes(1);
        expect(saveValues).toHaveBeenCalledWith({ ...storedValues, name: 'typed' });

        await act(async () => {
            jest.advanceTimersByTime(textInputDebounceMs);
        });
        expect(saveValues).toHaveBeenCalledTimes(1);
    });

    it('does not save an invalid value, even after blur', async () => {
        const { result, saveValues } = renderAutoSave();

        act(() => {
            result.current.changeTextField('quantity', 0);
        });
        await act(async () => {
            result.current.flushPendingValues();
            jest.advanceTimersByTime(textInputDebounceMs);
        });

        expect(saveValues).not.toHaveBeenCalled();
        expect(result.current.values?.quantity).toBe(0);
    });

    it('reverts to the stored value and reports the message at the rejected known field', async () => {
        const saveValues = jest.fn().mockRejectedValue({
            response: { data: { error: 'name refused', field: 'name' } },
        });
        const { result } = renderAutoSave({ saveValues });

        await act(async () => {
            result.current.changeField('name', 'refused');
        });

        expect(result.current.values?.name).toBe('stored');
        expect(result.current.getFieldError('name')).toBe('name refused');
        expect(result.current.sectionError).toBeUndefined();
        expect(result.current.saveStatus).toBe('idle');
    });

    it('reports a rejection at an unknown field as a section error', async () => {
        const saveValues = jest.fn().mockRejectedValue({
            response: { data: { error: 'strange field', field: 'unknown_field' } },
        });
        const { result } = renderAutoSave({ saveValues });

        await act(async () => {
            result.current.changeField('enabled', false);
        });

        expect(result.current.sectionError).toBe('strange field');
        expect(result.current.getFieldError('enabled')).toBeUndefined();
        expect(result.current.values?.enabled).toBe(true);
    });

    it('uses the fallback message when the rejection carries no backend message', async () => {
        const saveValues = jest.fn().mockRejectedValue(new Error('network'));
        const { result } = renderAutoSave({ saveValues });

        await act(async () => {
            result.current.changeField('enabled', false);
        });

        expect(result.current.sectionError).toBe(fallbackErrorMessage);
    });

    it('clears the field error when the field is edited again', async () => {
        const saveValues = jest.fn().mockRejectedValue({
            response: { data: { error: 'name refused', field: 'name' } },
        });
        const { result } = renderAutoSave({ saveValues });
        await act(async () => {
            result.current.changeField('name', 'refused');
        });

        act(() => {
            result.current.changeTextField('name', 'other');
        });

        expect(result.current.getFieldError('name')).toBeUndefined();
    });

    it('includes both changes in the second save when two changes happen while the first is in flight', async () => {
        let resolveFirstSave: () => void = () => undefined;
        const saveValues = jest
            .fn()
            .mockImplementationOnce(
                () =>
                    new Promise<void>((resolve) => {
                        resolveFirstSave = resolve;
                    })
            )
            .mockResolvedValue(undefined);
        const { result } = renderAutoSave({ saveValues });

        await act(async () => {
            result.current.changeField('enabled', false);
        });
        await act(async () => {
            result.current.changeField('quantity', 9);
        });

        expect(saveValues).toHaveBeenCalledTimes(2);
        expect(saveValues).toHaveBeenNthCalledWith(1, { ...storedValues, enabled: false });
        expect(saveValues).toHaveBeenNthCalledWith(2, {
            ...storedValues,
            enabled: false,
            quantity: 9,
        });

        await act(async () => {
            resolveFirstSave();
        });
        expect(result.current.saveStatus).toBe('saved');
    });

    it('saves a pending text change when the component unmounts', async () => {
        const { result, saveValues, unmount } = renderAutoSave();

        act(() => {
            result.current.changeTextField('name', 'left behind');
        });
        expect(saveValues).not.toHaveBeenCalled();

        await act(async () => {
            unmount();
        });

        expect(saveValues).toHaveBeenCalledTimes(1);
        expect(saveValues).toHaveBeenCalledWith({ ...storedValues, name: 'left behind' });
    });

    it('does not save and exposes no values while the stored values are not loaded', async () => {
        const { result, saveValues } = renderAutoSave({ storedValues: null });

        await act(async () => {
            result.current.changeField('enabled', false);
            result.current.flushPendingValues();
        });

        expect(saveValues).not.toHaveBeenCalled();
        expect(result.current.values).toBeNull();
    });

    describe('blur-only fields', () => {
        type SecretValues = { name: string; secret: string };
        const storedSecretValues: SecretValues = { name: 'stored', secret: '' };

        const renderSecretAutoSave = () => {
            const saveValues = jest.fn().mockResolvedValue(undefined);
            const hook = renderHook(() =>
                useSectionAutoSave<SecretValues>({
                    storedValues: storedSecretValues,
                    saveValues,
                    isFieldValueValid: (field, value) => field !== 'secret' || value !== '',
                    knownFields: ['name', 'secret'],
                    fallbackErrorMessage,
                    blurOnlyFields: ['secret'],
                })
            );
            return { ...hook, saveValues };
        };

        it('does not send the blur-only field on the debounce, on a plain blur or on unmount', async () => {
            const { result, saveValues, unmount } = renderSecretAutoSave();

            act(() => {
                result.current.changeBlurOnlyField('secret', 'hidden');
            });
            await act(async () => {
                jest.advanceTimersByTime(textInputDebounceMs);
                result.current.flushPendingValues();
                unmount();
            });

            expect(saveValues).not.toHaveBeenCalled();
        });

        it('sends the blur-only field with the stored values on its own blur', async () => {
            const { result, saveValues } = renderSecretAutoSave();

            act(() => {
                result.current.changeBlurOnlyField('secret', 'hidden');
            });
            await act(async () => {
                result.current.flushBlurOnlyValues();
            });

            expect(saveValues).toHaveBeenCalledTimes(1);
            expect(saveValues).toHaveBeenCalledWith({ name: 'stored', secret: 'hidden' });
            expect(result.current.values?.secret).toBe('');
        });

        it('keeps the blur-only field pending when the debounce saves another field', async () => {
            const { result, saveValues } = renderSecretAutoSave();

            act(() => {
                result.current.changeBlurOnlyField('secret', 'hidden');
                result.current.changeTextField('name', 'typed');
            });
            await act(async () => {
                jest.advanceTimersByTime(textInputDebounceMs);
            });

            expect(saveValues).toHaveBeenCalledWith({ name: 'typed', secret: '' });
            expect(result.current.values?.secret).toBe('hidden');
        });

        it('does not send an empty blur-only field', async () => {
            const { result, saveValues } = renderSecretAutoSave();

            act(() => {
                result.current.changeBlurOnlyField('secret', '');
            });
            await act(async () => {
                result.current.flushBlurOnlyValues();
            });

            expect(saveValues).not.toHaveBeenCalled();
        });
    });
});
