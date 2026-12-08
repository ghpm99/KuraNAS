import { fireEvent, render, screen, within } from '@testing-library/react';
import { MemoryRouter, useLocation } from 'react-router-dom';
import SettingsIndex from './SettingsIndex';
import { useSettingsSearch } from './useSettingsSearch';
import { settingsGroups, settingsSections } from './settingsSections';

const LocationProbe = () => {
    const { pathname, hash } = useLocation();
    return <output data-testid="location">{`${pathname}${hash}`}</output>;
};

const SettingsIndexWithSearch = () => {
    const search = useSettingsSearch();
    return <SettingsIndex search={search} />;
};

const renderIndex = () =>
    render(
        <MemoryRouter initialEntries={['/settings']}>
            <SettingsIndexWithSearch />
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

    it('filters the index by the typed text and hides groups without matches', () => {
        renderIndex();

        fireEvent.change(screen.getByRole('searchbox', { name: 'SETTINGS_SEARCH_LABEL' }), {
            target: { value: 'TRASH_PAGE_TITLE' },
        });

        const index = screen.getByRole('navigation', { name: 'SETTINGS_INDEX_LABEL' });
        expect(within(index).getAllByRole('link')).toHaveLength(1);
        expect(within(index).getByText('SETTINGS_GROUP_FILES')).toBeInTheDocument();
        expect(within(index).queryByText('SETTINGS_GROUP_GENERAL')).not.toBeInTheDocument();
    });

    it('shows the no results message when nothing matches', () => {
        renderIndex();

        fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'zzzzzz' } });

        expect(screen.getByText('SETTINGS_SEARCH_NO_RESULTS')).toBeInTheDocument();
        expect(screen.queryByRole('link')).not.toBeInTheDocument();
    });

    it('jumps to the first match when Enter is pressed', () => {
        renderIndex();
        const searchField = screen.getByRole('searchbox');

        fireEvent.change(searchField, { target: { value: 'SETTINGS_WEBDAV' } });
        fireEvent.keyDown(searchField, { key: 'Enter' });

        expect(screen.getByTestId('location')).toHaveTextContent('/settings#webdav');
    });

    it('scrolls to the first match on Enter even when the hash already points to it', () => {
        const webdavAnchor = document.createElement('div');
        webdavAnchor.id = 'webdav';
        const scrollIntoView = jest.fn();
        webdavAnchor.scrollIntoView = scrollIntoView;
        document.body.appendChild(webdavAnchor);
        render(
            <MemoryRouter initialEntries={['/settings#webdav']}>
                <SettingsIndexWithSearch />
            </MemoryRouter>
        );
        const searchField = screen.getByRole('searchbox');

        fireEvent.change(searchField, { target: { value: 'SETTINGS_WEBDAV' } });
        fireEvent.keyDown(searchField, { key: 'Enter' });

        expect(scrollIntoView).toHaveBeenCalledWith({ behavior: 'smooth', block: 'start' });
        webdavAnchor.remove();
    });

    it('does not navigate on Enter when nothing matches', () => {
        renderIndex();
        const searchField = screen.getByRole('searchbox');

        fireEvent.change(searchField, { target: { value: 'zzzzzz' } });
        fireEvent.keyDown(searchField, { key: 'Enter' });

        expect(screen.getByTestId('location')).toHaveTextContent('/settings');
        expect(screen.getByTestId('location')).not.toHaveTextContent('#');
    });

    it('resets the search with Escape and with the clear button', () => {
        renderIndex();
        const searchField = screen.getByRole('searchbox');

        fireEvent.change(searchField, { target: { value: 'zzzzzz' } });
        fireEvent.keyDown(searchField, { key: 'Escape' });
        expect(searchField).toHaveValue('');
        expect(screen.getAllByRole('link')).toHaveLength(settingsSections.length);

        fireEvent.change(searchField, { target: { value: 'SETTINGS_WEBDAV' } });
        fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_SEARCH_CLEAR' }));
        expect(searchField).toHaveValue('');
        expect(screen.getAllByRole('link')).toHaveLength(settingsSections.length);
    });

    it('filters the narrow select and keeps the search field', () => {
        mockViewportMatching(true);
        renderIndex();

        fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'SETTINGS_WEBDAV' } });

        expect(screen.getAllByRole('group')).toHaveLength(1);
        expect(screen.getAllByRole('option', { name: 'SETTINGS_WEBDAV_TITLE' })).toHaveLength(1);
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
