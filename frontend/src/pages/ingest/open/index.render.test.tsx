import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import { screen, waitFor } from '@testing-library/react';
import { Route, Routes, useLocation } from 'react-router-dom';
import OpenDownloadRedirectPage from './index';

const LocationProbe = () => {
    const location = useLocation();
    return <div data-testid="location">{location.pathname}</div>;
};

describe('pages/ingest/open without backend', () => {
    it('does not crash and falls back to the ingest screen', async () => {
        renderWithoutBackend(
            <Routes>
                <Route path="/open-download/:downloadId" element={<OpenDownloadRedirectPage />} />
                <Route path="*" element={<LocationProbe />} />
            </Routes>,
            ['/open-download/5']
        );

        await waitFor(() => expect(screen.getByTestId('location')).toHaveTextContent('/ingest'));
    });
});
