import { Link as RouterLink } from 'react-router-dom';
import { Card, CardContent, Link, Typography } from '@mui/material';

interface AnalyticsKpiCardProps {
    title: string;
    value: string;
    valueHref?: string;
    helpText?: string;
}

export default function AnalyticsKpiCard({
    title,
    value,
    valueHref,
    helpText,
}: AnalyticsKpiCardProps) {
    return (
        <Card>
            <CardContent>
                <Typography
                    variant="body2"
                    sx={{
                        color: 'text.secondary',
                    }}
                >
                    {title}
                </Typography>
                <Typography variant="h5" sx={{ mt: 1 }}>
                    {valueHref ? (
                        <Link component={RouterLink} to={valueHref}>
                            {value}
                        </Link>
                    ) : (
                        value
                    )}
                </Typography>
                {helpText ? (
                    <Typography
                        variant="caption"
                        sx={{
                            color: 'text.secondary',
                        }}
                    >
                        {helpText}
                    </Typography>
                ) : null}
            </CardContent>
        </Card>
    );
}
