import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import ImageDomainHeader from './ImageDomainHeader';
import ImageDomainNav from './ImageDomainNav';
import { getImageSectionFromPath } from './navigation';

describe('components/images domain shell', () => {
    it('renders contextual header and active nav tab from route', () => {
        renderWithoutBackend(
            <>
                <ImageDomainHeader />
                <ImageDomainNav />
            </>,
            ['/images/albums']
        );

        expect(screen.getByRole('heading', { name: 'IMAGES_SECTION_ALBUMS' })).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'UPLOAD_FILE' })).toBeInTheDocument();
        expect(screen.getByText('IMAGES_SECTION_ALBUMS_DESCRIPTION')).toBeInTheDocument();
        const activeLink = screen.getByRole('link', { name: /IMAGES_SECTION_ALBUMS/i });
        expect(activeLink).toHaveAttribute('href', '/images/albums');
        expect(activeLink).toHaveAttribute('aria-current', 'page');
    });

    it('exposes the favorites tab and resolves its section from the route', () => {
        renderWithoutBackend(
            <>
                <ImageDomainHeader />
                <ImageDomainNav />
            </>,
            ['/images/favorites']
        );

        expect(
            screen.getByRole('heading', { name: 'IMAGES_SECTION_FAVORITES' })
        ).toBeInTheDocument();
        expect(screen.getByRole('link', { name: /IMAGES_SECTION_FAVORITES/i })).toHaveAttribute(
            'aria-current',
            'page'
        );
        expect(getImageSectionFromPath('/images/favorites')).toBe('favorites');
    });
});
