import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import { screen, waitFor } from '@testing-library/react';
import { Route, Routes } from 'react-router-dom';
import OpenFileRedirectPage from './index';

describe('pages/files/open without backend', () => {
    it('does not crash and falls back to not found when the file cannot be resolved', async () => {
        renderWithoutBackend(
            <Routes>
                <Route path="/open-file/:fileId" element={<OpenFileRedirectPage />} />
            </Routes>,
            ['/open-file/7']
        );

        await waitFor(() =>
            expect(
                screen.getByRole('heading', { name: 'Página não encontrada' })
            ).toBeInTheDocument()
        );
    });
});
