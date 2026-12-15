import { fireEvent, screen, waitFor } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import { UploadQueueContextProvider } from '@/features/files/upload/uploadQueueContext';
import type { UploadQueue } from '@/features/files/upload/uploadQueueTypes';
import DocumentsLibraryEmptyState from './DocumentsLibraryEmptyState';

const mockGet = jest.fn();
const mockEnqueue = jest.fn();

jest.mock('@/service', () => ({
    apiBase: {
        get: (...args: unknown[]) => mockGet(...args),
    },
}));

const routeRequests = (libraries: unknown) => {
    mockGet.mockImplementation((url: string) => {
        if (url === '/libraries') return Promise.resolve({ data: libraries });
        if (url === '/files/by-disk-path') return Promise.resolve({ data: { id: 10 } });
        return Promise.reject(new Error('no backend'));
    });
};

const renderEmptyState = () =>
    renderWithoutBackend(
        <UploadQueueContextProvider value={{ enqueue: mockEnqueue } as unknown as UploadQueue}>
            <DocumentsLibraryEmptyState />
        </UploadQueueContextProvider>
    );

describe('DocumentsLibraryEmptyState', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it('renders without any backend', async () => {
        mockGet.mockRejectedValue(new Error('no backend'));

        expect(() => renderEmptyState()).not.toThrow();

        expect(
            await screen.findByRole('button', { name: 'DOCUMENTS_EMPTY_UPLOAD' })
        ).toBeDisabled();
    });

    it('enqueues picked files to the documents folder when configured', async () => {
        routeRequests([{ category: 'documents', path: '/data/docs' }]);
        renderEmptyState();

        const uploadButton = screen.getByRole('button', { name: 'DOCUMENTS_EMPTY_UPLOAD' });
        await waitFor(() => expect(uploadButton).toBeEnabled());
        expect(screen.queryByText('DOCUMENTS_EMPTY_CONFIGURE_FOLDER')).not.toBeInTheDocument();

        const pickedFile = new File(['conteudo'], 'contrato.pdf', { type: 'application/pdf' });
        fireEvent.change(screen.getByTestId('documents-empty-file-picker'), {
            target: { files: [pickedFile] },
        });

        expect(mockEnqueue).toHaveBeenCalledTimes(1);
        expect(mockEnqueue.mock.calls[0][1]).toBe(10);
    });

    it('disables upload and links to the libraries settings when not configured', async () => {
        routeRequests([]);
        renderEmptyState();

        const configureLink = await screen.findByRole('link', {
            name: 'DOCUMENTS_EMPTY_CONFIGURE_FOLDER',
        });

        expect(configureLink).toHaveAttribute('href', '/settings#libraries');
        expect(screen.getByRole('button', { name: 'DOCUMENTS_EMPTY_UPLOAD' })).toBeDisabled();
    });
});
