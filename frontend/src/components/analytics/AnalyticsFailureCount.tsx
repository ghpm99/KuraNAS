import { Link as RouterLink } from 'react-router-dom';
import { Link } from '@mui/material';
import { buildProcessingFailuresHref } from '@/components/analytics/processingFailuresHref';
import { type ProcessingStage } from '@/types/analytics';

interface AnalyticsFailureCountProps {
    count: number;
    stage?: ProcessingStage;
}

const AnalyticsFailureCount = ({ count, stage }: AnalyticsFailureCountProps) => {
    const formattedCount = count.toLocaleString();
    if (count <= 0) {
        return <>{formattedCount}</>;
    }

    return (
        <Link component={RouterLink} to={buildProcessingFailuresHref(stage)}>
            {formattedCount}
        </Link>
    );
};

export default AnalyticsFailureCount;
