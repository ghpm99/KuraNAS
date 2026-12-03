import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import { screen, waitFor } from '@testing-library/react';
import { Route, Routes, useLocation } from 'react-router-dom';
import OpenDownloadRedirectPage from './index';

jest.mock('@/service', () => {
    const actual = jest.requireActual('@/service');
    return { ...actual, apiBase: { ...actual.apiBase, get: jest.fn() } };
});

const mockedApiGet = apiBase.get as unknown as jest.Mock;

const LocationProbe = () => {
    const location = useLocation();
    return <div data-testid="location">{`${location.pathname}${location.search}`}</div>;
};

const renderOpenDownload = (entry: string) =>
    renderWithoutBackend(
        <Routes>
            <Route path="/open-download/:downloadId" element={<OpenDownloadRedirectPage />} />
            <Route path="*" element={<LocationProbe />} />
        </Routes>,
        [entry]
    );

const mockDownload = (overrides: Record<string, unknown>) => ({
    id: 5,
    state: 'completed',
    file_id: 7,
    ...overrides,
});

describe('pages/ingest/open', () => {
    beforeEach(() => {
        mockedApiGet.mockReset();
    });

    it('redirects to the downloaded file location when completed', async () => {
        mockedApiGet.mockImplementation(async (url: string) =>
            url === '/ingest/downloads/5'
                ? { data: mockDownload({}) }
                : { data: { file_id: 7, logical_path: '/data/Videos/clip one.mp4' } }
        );

        renderOpenDownload('/open-download/5');

        await waitFor(() =>
            expect(screen.getByTestId('location')).toHaveTextContent(
                '/files/data/Videos/clip%20one.mp4'
            )
        );
        expect(mockedApiGet).toHaveBeenCalledWith('/files/location/7');
    });

    it('falls back to the ingest screen when completed without file_id', async () => {
        mockedApiGet.mockResolvedValue({ data: mockDownload({ file_id: null }) });

        renderOpenDownload('/open-download/5');

        await waitFor(() => expect(screen.getByTestId('location')).toHaveTextContent('/ingest'));
        expect(mockedApiGet).not.toHaveBeenCalledWith(expect.stringContaining('/files/location'));
    });

    it.each(['failed', 'running', 'canceled'])(
        'falls back to the ingest screen when the download is %s',
        async (state) => {
            mockedApiGet.mockResolvedValue({ data: mockDownload({ state }) });

            renderOpenDownload('/open-download/5');

            await waitFor(() =>
                expect(screen.getByTestId('location')).toHaveTextContent('/ingest')
            );
            expect(mockedApiGet).not.toHaveBeenCalledWith(
                expect.stringContaining('/files/location')
            );
        }
    );

    it('falls back to the ingest screen when the file location is not found', async () => {
        mockedApiGet.mockImplementation(async (url: string) => {
            if (url === '/ingest/downloads/5') return { data: mockDownload({}) };
            throw new Error('not found');
        });

        renderOpenDownload('/open-download/5');

        await waitFor(() => expect(screen.getByTestId('location')).toHaveTextContent('/ingest'));
    });

    it('falls back to the ingest screen without calling the api for an invalid id', async () => {
        renderOpenDownload('/open-download/abc');

        await waitFor(() => expect(screen.getByTestId('location')).toHaveTextContent('/ingest'));
        expect(mockedApiGet).not.toHaveBeenCalledWith(expect.stringContaining('/ingest/downloads'));
    });
});
