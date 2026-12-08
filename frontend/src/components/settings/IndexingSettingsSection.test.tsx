import { fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import IndexingSettingsSection from './IndexingSettingsSection';

const mockStartReindex = jest.fn();
jest.mock('@/shared/hooks/useReindexJob', () => ({
    __esModule: true,
    default: () => ({ start: mockStartReindex, isRunning: false, progress: 0, jobId: null }),
}));

const defaultIndexing = {
    scan_on_startup: true,
    extract_metadata: true,
    generate_previews: true,
    index_document_text: true,
    scan_interval_hours: 24,
};

const renderSection = (overrides: Partial<Parameters<typeof IndexingSettingsSection>[0]> = {}) => {
    const onChange = jest.fn();
    const onTextChange = jest.fn();
    const onTextBlur = jest.fn();
    render(
        <QueryClientProvider client={new QueryClient()}>
            <IndexingSettingsSection
                indexing={defaultIndexing}
                isWorkersEnabled
                isDisabled={false}
                onChange={onChange}
                onTextChange={onTextChange}
                onTextBlur={onTextBlur}
                {...overrides}
            />
        </QueryClientProvider>
    );
    return { onChange, onTextChange, onTextBlur };
};

describe('components/settings/IndexingSettingsSection', () => {
    it('renders the four preferences with their defaults', () => {
        renderSection();

        expect(
            screen.getByRole('switch', { name: 'SETTINGS_INDEXING_EXTRACT_METADATA' })
        ).toBeChecked();
        expect(
            screen.getByRole('switch', { name: 'SETTINGS_INDEXING_GENERATE_PREVIEWS' })
        ).toBeChecked();
        expect(
            screen.getByRole('switch', { name: 'SETTINGS_INDEXING_INDEX_DOCUMENT_TEXT' })
        ).toBeChecked();
        expect(screen.getByLabelText('SETTINGS_INDEXING_SCAN_INTERVAL_HOURS')).toHaveValue(24);
    });

    it('does not offer the scan on startup preference', () => {
        renderSection();

        expect(screen.queryByText('SETTINGS_INDEXING_SCAN_ON_STARTUP')).not.toBeInTheDocument();
    });

    it('explains what happens when each preference is turned off', () => {
        renderSection();

        expect(screen.getByText('SETTINGS_INDEXING_EXTRACT_METADATA_EFFECT')).toBeInTheDocument();
        expect(screen.getByText('SETTINGS_INDEXING_GENERATE_PREVIEWS_EFFECT')).toBeInTheDocument();
        expect(
            screen.getByText('SETTINGS_INDEXING_INDEX_DOCUMENT_TEXT_EFFECT')
        ).toBeInTheDocument();
        expect(
            screen.getByText('SETTINGS_INDEXING_SCAN_INTERVAL_HOURS_EFFECT')
        ).toBeInTheDocument();
    });

    it.each([
        ['SETTINGS_INDEXING_EXTRACT_METADATA', 'extract_metadata'],
        ['SETTINGS_INDEXING_GENERATE_PREVIEWS', 'generate_previews'],
        ['SETTINGS_INDEXING_INDEX_DOCUMENT_TEXT', 'index_document_text'],
    ])('toggling %s reports %s as false', (label, field) => {
        const { onChange } = renderSection();

        fireEvent.click(screen.getByRole('switch', { name: label }));

        expect(onChange).toHaveBeenCalledWith(field, false);
    });

    it('reports the typed interval as a number through the debounced text channel', () => {
        const { onChange, onTextChange } = renderSection();

        fireEvent.change(screen.getByLabelText('SETTINGS_INDEXING_SCAN_INTERVAL_HOURS'), {
            target: { value: '48' },
        });

        expect(onTextChange).toHaveBeenCalledWith('scan_interval_hours', 48);
        expect(onChange).not.toHaveBeenCalled();
    });

    it('flushes the interval when the field loses focus', () => {
        const { onTextBlur } = renderSection();

        fireEvent.blur(screen.getByLabelText('SETTINGS_INDEXING_SCAN_INTERVAL_HOURS'));

        expect(onTextBlur).toHaveBeenCalledTimes(1);
    });

    it('shows the save status and the refusal message of the interval', () => {
        renderSection({
            saveStatus: 'saving',
            saveErrorMessage: 'Section refused',
            scanIntervalErrorMessage: 'Interval refused',
        });

        expect(screen.getByText('SETTINGS_SAVE_STATUS_SAVING')).toBeInTheDocument();
        expect(screen.getByText('Section refused')).toBeInTheDocument();
        expect(screen.getByText('Interval refused')).toBeInTheDocument();
        expect(
            screen.queryByText('SETTINGS_INDEXING_SCAN_INTERVAL_HOURS_EFFECT')
        ).not.toBeInTheDocument();
    });

    it.each([0, 169, 1.5])('flags %s as an invalid interval', (hours) => {
        renderSection({ indexing: { ...defaultIndexing, scan_interval_hours: hours } });

        expect(
            screen.getByText('SETTINGS_INDEXING_SCAN_INTERVAL_HOURS_INVALID')
        ).toBeInTheDocument();
    });

    it.each([1, 168])('accepts %s as a valid interval', (hours) => {
        renderSection({ indexing: { ...defaultIndexing, scan_interval_hours: hours } });

        expect(
            screen.queryByText('SETTINGS_INDEXING_SCAN_INTERVAL_HOURS_INVALID')
        ).not.toBeInTheDocument();
    });

    it('disables every control while disabled', () => {
        renderSection({ isDisabled: true });

        expect(
            screen.getByRole('switch', { name: 'SETTINGS_INDEXING_EXTRACT_METADATA' })
        ).toBeDisabled();
        expect(screen.getByLabelText('SETTINGS_INDEXING_SCAN_INTERVAL_HOURS')).toBeDisabled();
    });

    it('shows the workers warning when workers are off', () => {
        renderSection({ isWorkersEnabled: false });

        expect(screen.getByText('SETTINGS_INDEXING_WORKERS_OFF')).toBeInTheDocument();
    });

    it('starts a full reindex only after the confirmation', () => {
        renderSection();

        fireEvent.click(screen.getByText('SETTINGS_REINDEX_ALL'));
        expect(mockStartReindex).not.toHaveBeenCalled();
        fireEvent.click(screen.getByText('SETTINGS_REINDEX_CONFIRM'));

        expect(mockStartReindex).toHaveBeenCalledWith({ scope: 'all' });
    });
});
