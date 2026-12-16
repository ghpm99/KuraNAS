import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { I18nContextProvider } from '@/components/i18n/provider/i18nContext';
import UploadQueuePanel from './uploadQueuePanel';
import { UploadQueueContextProvider } from './uploadQueueContext';
import type { UploadItem, UploadQueue } from './uploadQueueTypes';

const buildItem = (overrides: Partial<UploadItem>): UploadItem => ({
    id: 'upload-1',
    file: new File(['x'], 'a.txt'),
    displayName: 'a.txt',
    onConflict: 'rename',
    status: 'queued',
    size: 1024,
    sentBytes: 0,
    progress: 0,
    ...overrides,
});

const buildQueue = (items: UploadItem[]): UploadQueue => ({
    items,
    conflictPolicy: 'rename',
    setConflictPolicy: jest.fn(),
    enqueue: jest.fn(),
    cancel: jest.fn(),
    cancelAll: jest.fn(),
    retry: jest.fn(),
    retryFailed: jest.fn(),
    clearFinished: jest.fn(),
    resolveConflict: jest.fn(),
    dismissConflict: jest.fn(),
});

const interpolate = (key: string, options: Record<string, string> = {}): string =>
    Object.entries(options).reduce(
        (text, [name, replacement]) => text.replace(`{{${name}}}`, replacement),
        {
            FILES_UPLOAD_PANEL_TITLE: 'Envios',
            FILES_UPLOAD_BATCH_PROGRESS: '{{finished}} de {{total}} · {{sent}} de {{size}}',
            FILES_UPLOAD_SUMMARY_SENT: '{{count}} enviados',
            FILES_UPLOAD_SUMMARY_FAILED: '{{count}} com falha',
            FILES_UPLOAD_SUMMARY_ALREADY_EXISTED: '{{count}} já existiam',
        }[key] ?? key
    );

const renderPanel = (items: UploadItem[]) =>
    render(
        <MemoryRouter>
            <I18nContextProvider value={{ t: interpolate }}>
                <UploadQueueContextProvider value={buildQueue(items)}>
                    <UploadQueuePanel />
                </UploadQueueContextProvider>
            </I18nContextProvider>
        </MemoryRouter>
    );

describe('UploadQueuePanel batch progress and summary', () => {
    it('renders a finished item without any i18n provider, only inside a router', () => {
        render(
            <MemoryRouter>
                <UploadQueueContextProvider
                    value={buildQueue([buildItem({ status: 'done', savedPath: '/Docs/a.txt' })])}
                >
                    <UploadQueuePanel />
                </UploadQueueContextProvider>
            </MemoryRouter>
        );

        expect(screen.getByRole('link', { name: 'a.txt' })).toBeInTheDocument();
    });

    it('shows files and bytes in the header and the overall bar while active', () => {
        renderPanel([
            buildItem({ id: 'u1', status: 'done', savedPath: '/Docs/a.txt' }),
            buildItem({ id: 'u2', displayName: 'b.txt', status: 'uploading', sentBytes: 512 }),
        ]);

        expect(screen.getByRole('status')).toHaveTextContent('Envios 1 de 2 · 1.50 KB de 2.00 KB');
        expect(screen.getByRole('progressbar', { name: 'Envios' })).toHaveAttribute(
            'aria-valuenow',
            '75'
        );
        expect(screen.queryByTestId('upload-batch-summary')).not.toBeInTheDocument();
    });

    it('shows the non-zero summary and no overall bar once everything finished', () => {
        renderPanel([
            buildItem({ id: 'u1', status: 'done', savedPath: '/Docs/a.txt' }),
            buildItem({ id: 'u2', status: 'renamed', savedPath: '/Docs/b.txt' }),
            buildItem({ id: 'u3', status: 'failed', error: 'boom' }),
        ]);

        expect(screen.getByTestId('upload-batch-summary')).toHaveTextContent(
            '2 enviados · 1 com falha'
        );
        expect(screen.queryByRole('progressbar', { name: 'Envios' })).not.toBeInTheDocument();
    });

    it('hides the summary while an item awaits a conflict decision', () => {
        renderPanel([
            buildItem({ id: 'u1', status: 'done' }),
            buildItem({ id: 'u2', status: 'awaitingDecision' }),
        ]);

        expect(screen.queryByTestId('upload-batch-summary')).not.toBeInTheDocument();
    });

    it('links a saved item to its file and keeps a failed item as plain text', () => {
        renderPanel([
            buildItem({
                id: 'u1',
                displayName: 'ok.txt',
                status: 'done',
                savedPath: '/Docs/ok.txt',
            }),
            buildItem({
                id: 'u2',
                displayName: 'bad.txt',
                status: 'failed',
                savedPath: '/Docs/bad.txt',
            }),
        ]);

        expect(screen.getByRole('link', { name: 'ok.txt' })).toHaveAttribute(
            'href',
            '/files/Docs/ok.txt'
        );
        expect(screen.queryByRole('link', { name: 'bad.txt' })).not.toBeInTheDocument();
        expect(screen.getByText('bad.txt')).toBeInTheDocument();
    });
});
