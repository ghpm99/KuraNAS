import { fireEvent, render, screen } from '@testing-library/react';
import SettingsGroupSection from './SettingsGroupSection';

describe('SettingsGroupSection without mocks', () => {
    it('renders header and children when the settings are available', () => {
        render(
            <SettingsGroupSection
                title="Players"
                description="Players description"
                isUnavailable={false}
                loadError={undefined}
                onRetry={jest.fn()}
            >
                <input aria-label="field" />
            </SettingsGroupSection>
        );

        expect(screen.getByRole('heading', { name: 'Players' })).toBeInTheDocument();
        expect(screen.getByLabelText('field')).toBeInTheDocument();
        expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    });

    it('shows the save status next to the title and the section-level save error', () => {
        render(
            <SettingsGroupSection
                title="Players"
                description="Players description"
                isUnavailable={false}
                loadError={undefined}
                onRetry={jest.fn()}
                saveStatus="saved"
                saveErrorMessage="Refused by the server"
            >
                <input aria-label="field" />
            </SettingsGroupSection>
        );

        expect(screen.getByRole('status')).toHaveTextContent('SETTINGS_SAVE_STATUS_SAVED');
        expect(screen.getByRole('alert')).toHaveTextContent('Refused by the server');
    });

    it('replaces the children by the load error and keeps the independent content', () => {
        const onRetry = jest.fn();
        render(
            <SettingsGroupSection
                title="Indexing"
                description="Indexing description"
                isUnavailable
                loadError={new Error('offline')}
                onRetry={onRetry}
                independentContent={<p>Scan status</p>}
            >
                <input aria-label="field" />
            </SettingsGroupSection>
        );

        expect(screen.queryByLabelText('field')).not.toBeInTheDocument();
        expect(screen.getByText('Scan status')).toBeInTheDocument();
        expect(screen.getByRole('alert')).toBeInTheDocument();

        fireEvent.click(screen.getByRole('button'));

        expect(onRetry).toHaveBeenCalledTimes(1);
    });
});
