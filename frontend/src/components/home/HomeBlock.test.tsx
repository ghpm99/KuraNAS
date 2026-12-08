import { fireEvent, render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import HomeBlock from './HomeBlock';

const renderBlock = (props: Partial<React.ComponentProps<typeof HomeBlock>> = {}) =>
    render(
        <MemoryRouter>
            <HomeBlock
                title="Recent files"
                description="Description"
                isLoading={false}
                isEmpty={false}
                emptyMessage="Nothing here"
                {...props}
            >
                <p>block content</p>
            </HomeBlock>
        </MemoryRouter>
    );

describe('components/home/HomeBlock', () => {
    it('renders the content without any provider or service', () => {
        renderBlock();

        expect(screen.getByRole('heading', { name: 'Recent files' })).toBeInTheDocument();
        expect(screen.getByText('block content')).toBeInTheDocument();
    });

    it('renders skeletons while loading', () => {
        const { container } = renderBlock({ isLoading: true });

        expect(container.querySelectorAll('.MuiSkeleton-root').length).toBe(3);
        expect(screen.queryByText('block content')).not.toBeInTheDocument();
    });

    it('renders the error with the server message and retries, never the empty state', () => {
        const retry = jest.fn();
        renderBlock({ isEmpty: true, failure: { message: 'disk offline', retry } });

        expect(screen.getByRole('alert')).toHaveTextContent('disk offline');
        expect(screen.queryByText('Nothing here')).not.toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'TRY_AGAIN' }));
        expect(retry).toHaveBeenCalledTimes(1);
    });

    it('falls back to the connection message when the server never answered', () => {
        renderBlock({ failure: { message: undefined, retry: jest.fn() } });

        expect(screen.getByRole('alert')).toHaveTextContent('CONNECTION_BANNER_UNAVAILABLE');
    });

    it('renders the empty state with the action to start', () => {
        renderBlock({
            isEmpty: true,
            emptyAction: { label: 'Open Files', to: '/files' },
        });

        expect(screen.getByText('Nothing here')).toBeInTheDocument();
        expect(screen.getByRole('link', { name: 'Open Files' })).toHaveAttribute('href', '/files');
        expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    });

    it('renders the empty state without action when none is given', () => {
        renderBlock({ isEmpty: true });

        expect(screen.getByText('Nothing here')).toBeInTheDocument();
        expect(screen.queryByRole('link', { name: 'Open Files' })).not.toBeInTheDocument();
    });

    it('renders the header link when label and destination are given', () => {
        renderBlock({ linkLabel: 'Files', linkTo: '/files' });

        expect(screen.getByRole('link', { name: 'Files' })).toHaveAttribute('href', '/files');
    });

    it('names the header link by the accessible name when one is given', () => {
        renderBlock({
            linkLabel: 'View all',
            linkAccessibleName: 'View all: Files',
            linkTo: '/files',
        });

        expect(screen.getByRole('link', { name: 'View all: Files' })).toHaveAttribute(
            'href',
            '/files'
        );
    });
});
