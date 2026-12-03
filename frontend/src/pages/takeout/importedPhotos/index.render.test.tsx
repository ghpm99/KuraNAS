import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import { screen, waitFor } from '@testing-library/react';
import { Route, Routes, useLocation } from 'react-router-dom';
import TakeoutImportedPhotosRedirectPage from './index';

const LocationProbe = () => {
    const location = useLocation();
    return <div data-testid="location">{`${location.pathname}${location.search}`}</div>;
};

describe('pages/takeout/importedPhotos without backend', () => {
    it('does not crash and ends on the unfiltered image folders route', async () => {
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

        await waitFor(() =>
            expect(screen.getByTestId('location')).toHaveTextContent(/^\/images\/folders$/)
        );
    });
});
