import { screen } from '@testing-library/react';
import AnalyticsEmptyState from './AnalyticsEmptyState';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';

describe('AnalyticsEmptyState without a backend', () => {
    it('renders the message for the given key', () => {
        renderWithoutBackend(<AnalyticsEmptyState messageKey="ANALYTICS_LARGEST_EMPTY" />);

        expect(screen.getByText('ANALYTICS_LARGEST_EMPTY')).toBeInTheDocument();
    });

    it('mounts with an empty message key', () => {
        const { container } = renderWithoutBackend(<AnalyticsEmptyState messageKey="" />);

        expect(container).toBeInTheDocument();
    });
});
