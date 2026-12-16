import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VideoDomainHeader from './VideoDomainHeader';
import VideoDomainNav from './VideoDomainNav';

describe('features/videos domain shell', () => {
    it('renders contextual header and active nav tab from route', () => {
        renderWithoutBackend(
            <>
                <VideoDomainHeader />
                <VideoDomainNav />
            </>,
            ['/videos/folders/archive-home']
        );

        expect(screen.getByRole('heading', { name: 'VIDEO_SECTION_FOLDERS' })).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'UPLOAD_FILE' })).toBeInTheDocument();
        expect(screen.getByText('VIDEO_SECTION_FOLDERS_DESCRIPTION')).toBeInTheDocument();
        const activeLink = screen.getByRole('link', { name: /VIDEO_SECTION_FOLDERS/i });
        expect(activeLink).toHaveAttribute('href', '/videos/folders');
        expect(activeLink).toHaveAttribute('aria-current', 'page');
    });
});
