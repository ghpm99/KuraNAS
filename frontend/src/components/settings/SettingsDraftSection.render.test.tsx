import { fireEvent, render, screen } from '@testing-library/react';
import SettingsDraftSection from './SettingsDraftSection';

describe('SettingsDraftSection without mocks', () => {
    it('renders header and children when the settings are available', () => {
        render(
            <SettingsDraftSection
                title="Players"
                description="Players description"
                isUnavailable={false}
                loadError={undefined}
                onRetry={jest.fn()}
            >
                <input aria-label="field" />
            </SettingsDraftSection>
        );

        expect(screen.getByRole('heading', { name: 'Players' })).toBeInTheDocument();
        expect(screen.getByLabelText('field')).toBeInTheDocument();
        expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    });

    it('replaces the children by the load error and keeps the independent content', () => {
        const onRetry = jest.fn();
        render(
            <SettingsDraftSection
                title="Indexing"
                description="Indexing description"
                isUnavailable
                loadError={new Error('offline')}
                onRetry={onRetry}
                independentContent={<p>Scan status</p>}
            >
                <input aria-label="field" />
            </SettingsDraftSection>
        );

        expect(screen.queryByLabelText('field')).not.toBeInTheDocument();
        expect(screen.getByText('Scan status')).toBeInTheDocument();
        expect(screen.getByRole('alert')).toBeInTheDocument();

        fireEvent.click(screen.getByRole('button'));

        expect(onRetry).toHaveBeenCalledTimes(1);
    });
});
