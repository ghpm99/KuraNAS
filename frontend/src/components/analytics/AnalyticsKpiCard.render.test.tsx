import { screen } from '@testing-library/react';
import AnalyticsKpiCard from './AnalyticsKpiCard';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';

describe('AnalyticsKpiCard without a backend', () => {
    it('renders title, value and help text', () => {
        renderWithoutBackend(
            <AnalyticsKpiCard title="Files" value="12" helpText="Indexed files" />
        );

        expect(screen.getByText('Files')).toBeInTheDocument();
        expect(screen.getByText('12')).toBeInTheDocument();
        expect(screen.getByText('Indexed files')).toBeInTheDocument();
    });

    it('renders without the optional help text', () => {
        renderWithoutBackend(<AnalyticsKpiCard title="Files" value="0" />);

        expect(screen.getByText('Files')).toBeInTheDocument();
        expect(screen.getByText('0')).toBeInTheDocument();
    });
});
