import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import SettingsSearchField from './SettingsSearchField';
import { findMatchingSettingsSectionIds } from './settingsSearch';

describe('SettingsSearchField render without mocks', () => {
    it('renders an accessible empty field without a clear button', () => {
        render(
            <MemoryRouter>
                <SettingsSearchField
                    search={{
                        query: '',
                        setQuery: () => undefined,
                        clearQuery: () => undefined,
                        isSearching: false,
                        matchingSectionIds: findMatchingSettingsSectionIds('', (key) => key),
                        firstMatchingSectionId: 'appearance',
                        hasNoResults: false,
                    }}
                />
            </MemoryRouter>
        );

        expect(screen.getByRole('searchbox', { name: 'SETTINGS_SEARCH_LABEL' })).toHaveValue('');
        expect(screen.queryByRole('button')).not.toBeInTheDocument();
    });
});
