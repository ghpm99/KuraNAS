import { act, fireEvent, screen, waitFor } from '@testing-library/react';
import { Link, Outlet } from 'react-router-dom';
import { apiBase } from '@/service';
import { renderWithoutBackendInDataRouter } from '@/shared/test/renderWithoutBackend';
import TakeoutImportScreen from './TakeoutImportScreen';
import TakeoutUploadQueueProvider from './TakeoutUploadQueueProvider';

jest.mock('./TakeoutImportHistory', () => ({
    __esModule: true,
    default: () => null,
}));

const renderShellWithTakeoutAndOtherPage = () =>
    renderWithoutBackendInDataRouter(
        [
            {
                element: (
                    <TakeoutUploadQueueProvider>
                        <Link to="/other">go-other</Link>
                        <Link to="/takeout">go-takeout</Link>
                        <Outlet />
                    </TakeoutUploadQueueProvider>
                ),
                children: [
                    { path: '/takeout', element: <TakeoutImportScreen /> },
                    { path: '/other', element: <div>other-page</div> },
                ],
            },
        ],
        ['/takeout']
    );

const selectFile = (container: HTMLElement, file: File) => {
    const fileInput = container.querySelector('input[type="file"]') as HTMLInputElement;
    act(() => {
        fireEvent.change(fileInput, { target: { files: { length: 1, item: () => file } } });
    });
};

describe('TakeoutUploadQueueProvider', () => {
    afterEach(() => {
        jest.restoreAllMocks();
    });

    it('mounts without a backend and renders its children', () => {
        renderWithoutBackendInDataRouter([
            { path: '*', element: <TakeoutUploadQueueProvider><p>child-content</p></TakeoutUploadQueueProvider> },
        ]);

        expect(screen.getByText('child-content')).toBeInTheDocument();
    });

    it('keeps the entry and its state after leaving the takeout screen and coming back', async () => {
        const { container, router } = renderShellWithTakeoutAndOtherPage();
        selectFile(container, new File(['a'], 'first.zip'));
        expect(screen.getByText(/first\.zip/)).toBeInTheDocument();

        await act(async () => {
            await router.navigate('/other');
        });
        expect(screen.getByText('other-page')).toBeInTheDocument();
        expect(screen.queryByText(/first\.zip/)).not.toBeInTheDocument();

        await act(async () => {
            await router.navigate('/takeout');
        });

        expect(screen.getByText(/first\.zip/)).toBeInTheDocument();
        expect(screen.getByText('TAKEOUT_QUEUE_WAITING')).toBeInTheDocument();
    });

    it('keeps an upload in progress listed after leaving through the confirmation dialog', async () => {
        const postSpy = jest.spyOn(apiBase, 'post').mockImplementation(((url: string) => {
            if (url === '/takeout/upload/init') {
                return Promise.resolve({ data: { upload_id: 'u1', chunk_size: 1024 } });
            }
            return new Promise(() => undefined);
        }) as typeof apiBase.post);
        const { container, router } = renderShellWithTakeoutAndOtherPage();
        selectFile(container, new File(['a'], 'first.zip'));
        fireEvent.click(screen.getByRole('button', { name: 'TAKEOUT_START_UPLOAD' }));
        await waitFor(() => expect(screen.queryByText('TAKEOUT_QUEUE_WAITING')).not.toBeInTheDocument());

        fireEvent.click(screen.getByText('go-other'));
        fireEvent.click(await screen.findByRole('button', { name: 'TAKEOUT_LEAVE_CONFIRM_LEAVE' }));
        await waitFor(() => expect(screen.getByText('other-page')).toBeInTheDocument());

        await act(async () => {
            await router.navigate('/takeout');
        });

        expect(screen.getByText(/first\.zip/)).toBeInTheDocument();
        expect(screen.queryByText('TAKEOUT_QUEUE_WAITING')).not.toBeInTheDocument();
        expect(postSpy).toHaveBeenCalledWith('/takeout/upload/init', expect.anything(), expect.anything());
    });

    it('registers the beforeunload guard while busy even when the screen is not mounted', async () => {
        jest.spyOn(apiBase, 'post').mockImplementation(((url: string) => {
            if (url === '/takeout/upload/init') {
                return Promise.resolve({ data: { upload_id: 'u1', chunk_size: 1024 } });
            }
            return new Promise(() => undefined);
        }) as typeof apiBase.post);
        const { container } = renderShellWithTakeoutAndOtherPage();
        selectFile(container, new File(['a'], 'first.zip'));
        const registrations = jest.spyOn(window, 'addEventListener');
        fireEvent.click(screen.getByRole('button', { name: 'TAKEOUT_START_UPLOAD' }));
        fireEvent.click(screen.getByText('go-other'));
        fireEvent.click(await screen.findByRole('button', { name: 'TAKEOUT_LEAVE_CONFIRM_LEAVE' }));
        await waitFor(() => expect(screen.getByText('other-page')).toBeInTheDocument());

        const beforeUnloadRegistrations = registrations.mock.calls.filter(
            ([eventName]) => eventName === 'beforeunload'
        );
        expect(beforeUnloadRegistrations.length).toBeGreaterThan(0);
        const event = new Event('beforeunload', { cancelable: true }) as BeforeUnloadEvent;
        window.dispatchEvent(event);
        expect(event.defaultPrevented).toBe(true);
    });
});
