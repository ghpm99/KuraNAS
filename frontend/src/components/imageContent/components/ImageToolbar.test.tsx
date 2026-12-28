import { fireEvent, screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import ImageToolbar from './ImageToolbar';

const mockNavigate = jest.fn();

jest.mock('react-router-dom', () => ({
    ...jest.requireActual('react-router-dom'),
    useNavigate: () => mockNavigate,
}));

describe('ImageToolbar', () => {
    it('renders without any backend', () => {
        renderWithoutBackend(
            <ImageToolbar
                title="Library"
                summary="3 photos"
                search=""
                isSearchVisible
                onSearchChange={jest.fn()}
            />
        );

        expect(screen.getByRole('heading', { name: 'Library' })).toBeInTheDocument();
        expect(screen.getByText('3 photos')).toBeInTheDocument();
    });

    it('navigates to the images-only duplicates view', () => {
        renderWithoutBackend(
            <ImageToolbar
                title="Library"
                summary=""
                search=""
                isSearchVisible
                onSearchChange={jest.fn()}
            />
        );

        fireEvent.click(screen.getByRole('button', { name: /IMAGES_DUPLICATES_ACTION/ }));

        expect(mockNavigate).toHaveBeenCalledWith('/analytics?type=image');
    });

    it('reports typed search text and can hide the search box', () => {
        const onSearchChange = jest.fn();
        const { rerender } = renderWithoutBackend(
            <ImageToolbar
                title="Library"
                summary=""
                search=""
                isSearchVisible
                onSearchChange={onSearchChange}
            />
        );

        fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'beach' } });
        expect(onSearchChange).toHaveBeenCalledWith('beach');

        rerender(
            <ImageToolbar
                title="Library"
                summary=""
                search=""
                isSearchVisible={false}
                onSearchChange={onSearchChange}
            />
        );
        expect(screen.queryByRole('searchbox')).not.toBeInTheDocument();
    });

    it('tells that only names are searched while the AI analysis is off', () => {
        renderWithoutBackend(
            <ImageToolbar
                title="Library"
                summary=""
                search=""
                isSearchVisible
                isContentSearchEnabled={false}
                onSearchChange={jest.fn()}
            />
        );

        expect(
            screen.getByRole('searchbox', { name: 'IMAGES_SEARCH_PLACEHOLDER_NAME_ONLY' })
        ).toBeInTheDocument();
    });
});
