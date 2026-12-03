import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import { screen, waitFor } from '@testing-library/react';
import { Route, Routes, useLocation } from 'react-router-dom';
import TakeoutImportedPhotosRedirectPage from './index';

jest.mock('@/service', () => {
    const actual = jest.requireActual('@/service');
    return { ...actual, apiBase: { ...actual.apiBase, get: jest.fn() } };
});

const mockedApiGet = apiBase.get as unknown as jest.Mock;

const LocationProbe = () => {
    const location = useLocation();
    return <div data-testid="location">{`${location.pathname}${location.search}`}</div>;
};

const renderRedirect = () =>
    renderWithoutBackend(
        <Routes>
            <Route
                path="/takeout/imported-photos"
                element={<TakeoutImportedPhotosRedirectPage />}
            />
            <Route path="*" element={<LocationProbe />} />
        </Routes>,
        ['/takeout/imported-photos']
    );

describe('pages/takeout/importedPhotos', () => {
    beforeEach(() => {
        mockedApiGet.mockReset();
    });

    it('opens the image folders route filtered by the takeout folder', async () => {
        mockedApiGet.mockImplementation(async (url: string) => {
            if (url.includes('libraries')) {
                return { data: [{ category: 'images', path: '/data/Imagens' }] };
            }
            return { data: { path: '/data/Imagens' } };
        });

        renderRedirect();

        await waitFor(() =>
            expect(screen.getByTestId('location')).toHaveTextContent(
                '/images/folders?folder=%2Fdata%2FImagens%2Ftakeout'
            )
        );
    });
});
