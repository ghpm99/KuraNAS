import { fireEvent, render, screen, within } from '@testing-library/react';
import StorageRootsSettingsSection from './StorageRootsSettingsSection';

jest.mock('./TestPathAction', () => ({
    __esModule: true,
    default: () => null,
}));

jest.mock('./RootIndexingProgress', () => ({
    __esModule: true,
    default: ({ jobId }: { jobId: number }) => <span>{`indexing-job-${jobId}`}</span>,
}));

jest.mock('./StorageRootFacts', () => ({
    __esModule: true,
    default: () => null,
}));

const mockStartReindex = jest.fn();
jest.mock('@/shared/hooks/useReindexJob', () => ({
    __esModule: true,
    default: () => ({ start: mockStartReindex, isRunning: false, progress: 0, jobId: null }),
}));

const mockHandleAdd = jest.fn();
const mockHandleToggle = jest.fn();
const mockRequestRemoval = jest.fn();
const mockCancelRemoval = jest.fn();
const mockConfirmRemoval = jest.fn();
const mockSetPath = jest.fn();
const mockSetLabel = jest.fn();
const mockRetryLoad = jest.fn();
const mockUseStorageRootsSettings = jest.fn();

jest.mock('./useStorageRootsSettings', () => ({
    __esModule: true,
    default: () => mockUseStorageRootsSettings(),
}));

const sampleRoots = [
    { id: 1, path: '/mnt/dados', label: 'Dados', enabled: true, created_at: '2026-06-12' },
    { id: 2, path: '/mnt/midia', label: 'Midia', enabled: true, created_at: '2026-06-12' },
];

const createState = (overrides: Record<string, unknown> = {}) => ({
    t: (key: string) => key,
    roots: sampleRoots,
    primaryRootId: 1,
    isLoading: false,
    isAddingRoot: false,
    isRootBusy: () => false,
    hasError: false,
    loadErrorMessage: undefined,
    retryLoad: mockRetryLoad,
    path: '',
    label: '',
    setPath: mockSetPath,
    setLabel: mockSetLabel,
    handleAdd: mockHandleAdd,
    handleToggle: mockHandleToggle,
    indexingJobIdsByRootId: {},
    rootPendingRemoval: null,
    isRemoving: false,
    requestRemoval: mockRequestRemoval,
    cancelRemoval: mockCancelRemoval,
    confirmRemoval: mockConfirmRemoval,
    ...overrides,
});

describe('components/settings/StorageRootsSettingsSection', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockUseStorageRootsSettings.mockReturnValue(createState());
    });

    it('renders the roots with the primary protected', () => {
        render(<StorageRootsSettingsSection />);

        expect(screen.getByText('SETTINGS_STORAGE_ROOTS_TITLE')).toBeInTheDocument();
        expect(screen.getByText('/mnt/dados')).toBeInTheDocument();
        expect(screen.getByText('/mnt/midia')).toBeInTheDocument();
        expect(screen.getByText('SETTINGS_STORAGE_ROOTS_PRIMARY')).toBeInTheDocument();

        // The primary root's switch and remove button stay disabled.
        const switches = screen.getAllByRole('switch');
        expect(switches[0]).toBeDisabled();
        expect(switches[1]).not.toBeDisabled();

        const removeButtons = screen.getAllByText('SETTINGS_STORAGE_ROOTS_REMOVE');
        expect(removeButtons[0]).toBeDisabled();

        fireEvent.click(switches[1]!);
        expect(mockHandleToggle).toHaveBeenCalledWith(2, false);

        fireEvent.click(removeButtons[1]!);
        expect(mockRequestRemoval).toHaveBeenCalledWith(sampleRoots[1]);
    });

    it('disables only the add form while a root is being added', () => {
        mockUseStorageRootsSettings.mockReturnValue(
            createState({ isAddingRoot: true, path: '/mnt/novo' })
        );
        render(<StorageRootsSettingsSection />);

        screen.getAllByRole('textbox').forEach((input) => expect(input).toBeDisabled());
        expect(screen.getByText('SETTINGS_STORAGE_ROOTS_ADD')).toBeDisabled();
        expect(screen.getAllByRole('switch')[1]).not.toBeDisabled();
        expect(screen.getAllByText('SETTINGS_STORAGE_ROOTS_REMOVE')[1]).not.toBeDisabled();
    });

    it('disables only the busy root row controls', () => {
        mockUseStorageRootsSettings.mockReturnValue(
            createState({ isRootBusy: (rootId: number) => rootId === 2 })
        );
        render(<StorageRootsSettingsSection />);

        expect(screen.getAllByRole('switch')[1]).toBeDisabled();
        expect(screen.getAllByText('SETTINGS_STORAGE_ROOTS_REMOVE')[1]).toBeDisabled();
        screen.getAllByRole('textbox').forEach((input) => expect(input).not.toBeDisabled());
    });

    it('shows the empty state with an add action that focuses the path field', () => {
        mockUseStorageRootsSettings.mockReturnValue(
            createState({ roots: [], primaryRootId: undefined })
        );
        render(<StorageRootsSettingsSection />);

        expect(screen.getByRole('status')).toHaveTextContent('SETTINGS_STORAGE_ROOTS_EMPTY');
        const [, emptyStateAddButton] = screen.getAllByText('SETTINGS_STORAGE_ROOTS_ADD');
        fireEvent.click(emptyStateAddButton!);
        expect(screen.getAllByRole('textbox')[0]).toHaveFocus();
    });

    it('submits a new root when the path is filled', () => {
        mockUseStorageRootsSettings.mockReturnValue(createState({ path: '/mnt/backup' }));
        render(<StorageRootsSettingsSection />);

        fireEvent.click(screen.getByText('SETTINGS_STORAGE_ROOTS_ADD'));
        expect(mockHandleAdd).toHaveBeenCalled();
    });

    it('forwards typed values to the form state', () => {
        render(<StorageRootsSettingsSection />);

        const [pathInput, labelInput] = screen.getAllByRole('textbox');
        fireEvent.change(pathInput!, { target: { value: '/mnt/novo' } });
        expect(mockSetPath).toHaveBeenCalledWith('/mnt/novo');
        fireEvent.change(labelInput!, { target: { value: 'Novo' } });
        expect(mockSetLabel).toHaveBeenCalledWith('Novo');
    });

    it('renders the loading state', () => {
        mockUseStorageRootsSettings.mockReturnValue(createState({ isLoading: true }));
        render(<StorageRootsSettingsSection />);

        expect(screen.getByRole('progressbar')).toBeInTheDocument();
        expect(screen.queryByText('SETTINGS_STORAGE_ROOTS_ADD')).not.toBeInTheDocument();
    });

    it('shows the load error with the server message and a retry instead of the empty state', () => {
        mockUseStorageRootsSettings.mockReturnValue(
            createState({ hasError: true, roots: [], loadErrorMessage: 'banco indisponível' })
        );
        render(<StorageRootsSettingsSection />);

        expect(screen.getByRole('alert')).toHaveTextContent('SETTINGS_STORAGE_ROOTS_LOAD_ERROR');
        expect(screen.getByText('banco indisponível')).toBeInTheDocument();
        expect(screen.queryByText('SETTINGS_STORAGE_ROOTS_EMPTY')).not.toBeInTheDocument();
        expect(screen.queryByRole('textbox')).not.toBeInTheDocument();
        fireEvent.click(screen.getByRole('button'));
        expect(mockRetryLoad).toHaveBeenCalledTimes(1);
    });

    it('starts a reindex of the chosen root after the confirmation', () => {
        render(<StorageRootsSettingsSection />);

        fireEvent.click(screen.getAllByText('SETTINGS_REINDEX_ROOT')[1] as HTMLElement);
        fireEvent.click(screen.getByText('SETTINGS_REINDEX_CONFIRM'));

        expect(mockStartReindex).toHaveBeenCalledWith({ scope: 'root', rootId: 2 });
    });

    it('asks for confirmation before removing, saying the root only leaves the index', () => {
        mockUseStorageRootsSettings.mockReturnValue(
            createState({ rootPendingRemoval: sampleRoots[1] })
        );
        render(<StorageRootsSettingsSection />);

        const dialog = screen.getByRole('dialog');
        expect(dialog).toHaveTextContent('SETTINGS_STORAGE_ROOTS_REMOVE_TITLE');
        expect(dialog).toHaveTextContent('SETTINGS_STORAGE_ROOTS_REMOVE_MESSAGE');
        fireEvent.click(within(dialog).getByRole('button', { name: 'SETTINGS_STORAGE_ROOTS_REMOVE' }));
        expect(mockConfirmRemoval).toHaveBeenCalledTimes(1);
    });

    it('shows the indexing progress only on the row whose indexing was started', () => {
        mockUseStorageRootsSettings.mockReturnValue(
            createState({ indexingJobIdsByRootId: { 2: 6732 } })
        );
        render(<StorageRootsSettingsSection />);

        expect(screen.getAllByText(/^indexing-job-/)).toHaveLength(1);
        expect(screen.getByText('indexing-job-6732')).toBeInTheDocument();
    });
});
