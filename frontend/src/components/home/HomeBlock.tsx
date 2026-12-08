import { Button, Skeleton } from '@mui/material';
import { Link as RouterLink } from 'react-router-dom';
import type { ReactNode } from 'react';
import HomeBlockError from './HomeBlockError';
import type { HomeQueryFailure } from './homeQueryFailure';
import styles from './HomeScreen.module.css';

export type HomeBlockEmptyAction = {
    label: string;
    to: string;
};

interface HomeBlockProps {
    title: string;
    description: string;
    linkLabel?: string;
    linkAccessibleName?: string;
    linkTo?: string;
    isLoading: boolean;
    failure?: HomeQueryFailure | null;
    isEmpty: boolean;
    emptyMessage: string;
    emptyAction?: HomeBlockEmptyAction;
    skeletonHeight?: number;
    skeletonCount?: number;
    skeletonVariant?: 'rectangular' | 'rounded';
    className?: string;
    children: ReactNode;
}

const HomeBlock = ({
    title,
    description,
    linkLabel,
    linkAccessibleName,
    linkTo,
    isLoading,
    failure = null,
    isEmpty,
    emptyMessage,
    emptyAction,
    skeletonHeight = 72,
    skeletonCount = 3,
    skeletonVariant = 'rectangular',
    className,
    children,
}: HomeBlockProps) => {
    const renderBody = () => {
        if (isLoading) {
            return (
                <div className={styles.recentList}>
                    {Array.from({ length: skeletonCount }).map((_, index) => (
                        <Skeleton key={index} variant={skeletonVariant} height={skeletonHeight} />
                    ))}
                </div>
            );
        }

        if (failure) {
            return <HomeBlockError sectionName={title} failure={failure} />;
        }

        if (isEmpty) {
            return (
                <div className={styles.emptyState}>
                    <p className={styles.emptyTitle}>{emptyMessage}</p>
                    {emptyAction ? (
                        <Button component={RouterLink} to={emptyAction.to} variant="outlined">
                            {emptyAction.label}
                        </Button>
                    ) : null}
                </div>
            );
        }

        return children;
    };

    return (
        <section className={`${styles.panel}${className ? ` ${className}` : ''}`}>
            <div className={styles.sectionHeader}>
                <div>
                    <h2 className={styles.sectionTitle}>{title}</h2>
                    <p className={styles.sectionDescription}>{description}</p>
                </div>
                {linkLabel && linkTo ? (
                    <Button
                        component={RouterLink}
                        to={linkTo}
                        variant="text"
                        aria-label={linkAccessibleName}
                    >
                        {linkLabel}
                    </Button>
                ) : null}
            </div>
            {renderBody()}
        </section>
    );
};

export default HomeBlock;
