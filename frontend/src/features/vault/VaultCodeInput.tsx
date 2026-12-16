import { TextField } from '@mui/material';
import { useEffect, useRef, useState, type ChangeEvent } from 'react';

export const vaultCodeLength = 6;

type VaultCodeInputProps = {
    label: string;
    isDisabled?: boolean;
    onComplete: (code: string) => void;
};

const keepOnlyDigits = (rawValue: string): string =>
    rawValue.replace(/\D/g, '').slice(0, vaultCodeLength);

/**
 * Six-digit field that takes focus on mount and calls `onComplete` as soon as the sixth
 * digit is typed or pasted. Remount it (via `key`) to clear it after a failed attempt.
 */
const VaultCodeInput = ({ label, isDisabled = false, onComplete }: VaultCodeInputProps) => {
    const [code, setCode] = useState('');
    const inputRef = useRef<HTMLInputElement>(null);

    useEffect(() => {
        inputRef.current?.focus();
    }, []);

    const handleChange = (event: ChangeEvent<HTMLInputElement>) => {
        const digits = keepOnlyDigits(event.target.value);
        setCode(digits);
        if (digits.length === vaultCodeLength) onComplete(digits);
    };

    return (
        <TextField
            value={code}
            onChange={handleChange}
            label={label}
            disabled={isDisabled}
            inputRef={inputRef}
            autoComplete="one-time-code"
            slotProps={{
                htmlInput: {
                    inputMode: 'numeric',
                    maxLength: vaultCodeLength,
                    pattern: '[0-9]*',
                    style: { letterSpacing: '0.4em', fontSize: '1.4rem', textAlign: 'center' },
                },
            }}
            fullWidth
        />
    );
};

export default VaultCodeInput;
