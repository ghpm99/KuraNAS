import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import JobDetailLink from './JobDetailLink';

describe('JobDetailLink without a backend', () => {
    it('links to the job detail when the job id exists', () => {
        renderWithoutBackend(<JobDetailLink jobId={7} />);

        expect(screen.getByRole('link')).toHaveAttribute('href', '/jobs/7');
    });

    it('renders nothing without a job id', () => {
        const { container } = renderWithoutBackend(<JobDetailLink jobId={null} />);

        expect(container).toBeEmptyDOMElement();
    });

    it('renders nothing when the job id is missing from a partial payload', () => {
        const { container } = renderWithoutBackend(<JobDetailLink />);

        expect(container).toBeEmptyDOMElement();
    });
});
