import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import { screen, waitFor } from '@testing-library/react';
import { Route, Routes, useLocation } from 'react-router-dom';
import OpenFileRedirectPage from './index';

jest.mock('@/service', () => {
    const actual = jest.requireActual('@/service');
    return { ...actual, apiBase: { ...actual.apiBase, get: jest.fn() } };
});

const mockedApiGet = apiBase.get as unknown as jest.Mock;

const LocationProbe = () => {
    const location = useLocation();
    return <div data-testid="location">{`${location.pathname}${location.search}`}</div>;
};

const renderOpenFile = (entry: string) =>
    renderWithoutBackend(
        <Routes>
            <Route path="/open-file/:fileId" element={<OpenFileRedirectPage />} />
            <Route path="*" element={<LocationProbe />} />
        </Routes>,
        [entry]
    );

describe('pages/files/open', () => {
    beforeEach(() => {
        mockedApiGet.mockReset();
    });

    it('redirects to the file browser at the resolved logical path', async () => {
        mockedApiGet.mockResolvedValue({
            data: { file_id: 7, logical_path: '/data/Videos/clip one.mp4' },
        });

        renderOpenFile('/open-file/7');

        await waitFor(() =>
            expect(screen.getByTestId('location')).toHaveTextContent(
                '/files/data/Videos/clip%20one.mp4'
            )
        );
        expect(mockedApiGet).toHaveBeenCalledWith('/files/location/7');
    });

    it('shows not found when the file does not exist', async () => {
        mockedApiGet.mockRejectedValue(new Error('not found'));

        renderOpenFile('/open-file/7');

        await waitFor(() =>
            expect(
                screen.getByRole('heading', { name: 'Página não encontrada' })
            ).toBeInTheDocument()
        );
    });

    it('shows not found without calling the api for an invalid id', async () => {
        renderOpenFile('/open-file/abc');

        await waitFor(() =>
            expect(
                screen.getByRole('heading', { name: 'Página não encontrada' })
            ).toBeInTheDocument()
        );
        expect(mockedApiGet).not.toHaveBeenCalledWith(expect.stringContaining('/files/location'));
    });
});
