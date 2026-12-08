import { fireEvent, render, screen, within } from '@testing-library/react';
import { MemoryRouter, useLocation } from 'react-router-dom';
import SettingsIndex from './SettingsIndex';
import { settingsGroups, settingsSections } from './settingsSections';

const LocationProbe = () => {
    const { pathname, hash } = useLocation();
    return <output data-testid="location">{`${pathname}${hash}`}</output>;
};

const renderIndex = () =>
    render(
        <MemoryRouter initialEntries={['/settings']}>
            <SettingsIndex />
            <LocationProbe />
        </MemoryRouter>
    );

const mockViewportMatching = (isMatching: boolean) => {
    Object.defineProperty(window, 'matchMedia', {
        writable: true,
        configurable: true,
        value: (query: string) => ({
            matches: isMatching,
            media: query,
            addEventListener: jest.fn(),
            removeEventListener: jest.fn(),
            addListener: jest.fn(),
            removeListener: jest.fn(),
            dispatchEvent: jest.fn(),
            onchange: null,
        }),
    });
};

describe('SettingsIndex', () => {
    afterEach(() => {
        Reflect.deleteProperty(window, 'matchMedia');
    });

    it('renders on a wide screen without any provider or backend', () => {
        renderIndex();

        expect(
            screen.getByRole('navigation', { name: 'SETTINGS_INDEX_LABEL' })
        ).toBeInTheDocument();
        expect(screen.queryByRole('combobox')).not.toBeInTheDocument();
    });

    it('lists every group and links every section to its hash route', () => {
        renderIndex();

        const index = screen.getByRole('navigation', { name: 'SETTINGS_INDEX_LABEL' });
        settingsGroups.forEach((group) => {
            expect(within(index).getByText(group.labelKey)).toBeInTheDocument();
        });
        settingsSections.forEach((section) => {
            expect(within(index).getByRole('link', { name: section.labelKey })).toHaveAttribute(
                'href',
                `/settings#${section.id}`
            );
        });
    });

    it('navigates to the section hash when a link is clicked', () => {
        renderIndex();

        fireEvent.click(screen.getByRole('link', { name: 'TRASH_PAGE_TITLE' }));

        expect(screen.getByTestId('location')).toHaveTextContent('/settings#trash');
    });

    it('offers a grouped select on a narrow screen that navigates to the chosen section', () => {
        mockViewportMatching(true);
        renderIndex();

        const jumpSelect = screen.getByLabelText('SETTINGS_INDEX_JUMP_TO');
        expect(screen.queryByRole('link')).not.toBeInTheDocument();
        expect(screen.getAllByRole('group')).toHaveLength(settingsGroups.length);

        fireEvent.change(jumpSelect, { target: { value: 'webdav' } });

        expect(screen.getByTestId('location')).toHaveTextContent('/settings#webdav');
    });
});
