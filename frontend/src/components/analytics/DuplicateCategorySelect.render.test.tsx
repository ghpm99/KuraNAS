import { fireEvent, screen, within } from '@testing-library/react';
import DuplicateCategorySelect from './DuplicateCategorySelect';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';

describe('DuplicateCategorySelect without a backend', () => {
    it('shows the all-categories option when no category is selected', () => {
        renderWithoutBackend(
            <DuplicateCategorySelect category={undefined} onChange={() => undefined} />
        );

        expect(screen.getByRole('combobox')).toHaveTextContent('ANALYTICS_DUPLICATE_TYPE_ALL');
    });

    it('shows the selected category', () => {
        renderWithoutBackend(
            <DuplicateCategorySelect category="video" onChange={() => undefined} />
        );

        expect(screen.getByRole('combobox')).toHaveTextContent('ANALYTICS_DUPLICATE_TYPE_VIDEO');
    });

    it('reports the chosen category and clears it back to undefined', () => {
        const onChange = jest.fn();
        renderWithoutBackend(<DuplicateCategorySelect category="video" onChange={onChange} />);

        fireEvent.mouseDown(screen.getByRole('combobox'));
        fireEvent.click(
            within(screen.getByRole('listbox')).getByText('ANALYTICS_DUPLICATE_TYPE_IMAGE')
        );
        expect(onChange).toHaveBeenLastCalledWith('image');

        fireEvent.mouseDown(screen.getByRole('combobox'));
        fireEvent.click(
            within(screen.getByRole('listbox')).getByText('ANALYTICS_DUPLICATE_TYPE_ALL')
        );
        expect(onChange).toHaveBeenLastCalledWith(undefined);
    });
});
