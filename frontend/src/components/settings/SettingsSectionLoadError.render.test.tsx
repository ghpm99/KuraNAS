import { fireEvent, render, screen } from '@testing-library/react';
import SettingsSectionLoadError from './SettingsSectionLoadError';

describe('SettingsSectionLoadError without mocks', () => {
    it('renders the fallback message and calls retry without any provider', () => {
        const onRetry = jest.fn();
        render(
            <SettingsSectionLoadError fallbackMessageKey="SETTINGS_LOAD_ERROR" onRetry={onRetry} />
        );

        expect(screen.getByRole('alert')).toBeInTheDocument();
        expect(screen.getByText('SETTINGS_LOAD_ERROR')).toBeInTheDocument();

        fireEvent.click(screen.getByRole('button'));

        expect(onRetry).toHaveBeenCalledTimes(1);
    });

    it('shows the backend message when the error carries one', () => {
        const error = { response: { data: { error: 'servidor indisponível' } } };
        render(
            <SettingsSectionLoadError
                error={error}
                fallbackMessageKey="SETTINGS_LOAD_ERROR"
                onRetry={jest.fn()}
            />
        );

        expect(screen.getByText('servidor indisponível')).toBeInTheDocument();
    });

    it('tolerates an unknown error shape', () => {
        render(
            <SettingsSectionLoadError
                error={42}
                fallbackMessageKey="SETTINGS_LOAD_ERROR"
                onRetry={jest.fn()}
            />
        );

        expect(screen.getByText('SETTINGS_LOAD_ERROR')).toBeInTheDocument();
    });
});
