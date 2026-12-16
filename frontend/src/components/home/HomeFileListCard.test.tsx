import { fireEvent, render, screen } from '@testing-library/react';
import HomeFileListCard from './HomeFileListCard';

describe('components/home/HomeFileListCard', () => {
    it('renders a file that only has id and name without any provider', () => {
        render(<HomeFileListCard file={{ id: 1, name: 'bare.txt' } as never} onClick={jest.fn()} />);

        expect(screen.getByRole('heading', { name: 'bare.txt' })).toBeInTheDocument();
    });

    it('keeps the file type label whole inside a single clamped element', () => {
        render(
            <HomeFileListCard
                file={{ id: 2, name: 'notes.txt', format: '.txt' } as never}
                onClick={jest.fn()}
            />
        );

        const label = screen.getByText('DOCUMENT_TXT');
        expect(label.tagName).toBe('SPAN');
        expect(label.parentElement).toHaveClass('recentIcon');
    });

    it('calls onClick when the card is pressed', () => {
        const onClick = jest.fn();
        render(<HomeFileListCard file={{ id: 3, name: 'a.txt' } as never} onClick={onClick} />);

        fireEvent.click(screen.getByRole('button'));

        expect(onClick).toHaveBeenCalledTimes(1);
    });
});
