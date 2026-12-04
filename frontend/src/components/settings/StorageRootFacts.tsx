import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import { useQuery, type UseQueryResult } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { settingsStaleTimeMs } from '@/components/providers/queryFreshness';
import {
	getStorageRootIndexedItems,
	getStorageRootSituation,
	getStorageRootVolumeSpace,
} from '@/service/storageRoots';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { formatSize } from '@/shared/utils/formatSize';
import type {
	StorageRootIndexedItemsDto,
	StorageRootSituation,
	StorageRootSituationDto,
	StorageRootVolumeSpaceDto,
} from '@/types/storageRoots';
import styles from './StorageRootsSettingsSection.module.css';

type StorageRootFactsProps = {
	rootId: number;
};

const situationColors: Record<StorageRootSituation, 'success' | 'default' | 'warning'> = {
	active: 'success',
	disabled: 'default',
	unavailable: 'warning',
};

const situationLabelKeys: Record<StorageRootSituation, string> = {
	active: 'SETTINGS_STORAGE_ROOTS_SITUATION_ACTIVE',
	disabled: 'SETTINGS_STORAGE_ROOTS_SITUATION_DISABLED',
	unavailable: 'SETTINGS_STORAGE_ROOTS_SITUATION_UNAVAILABLE',
};

const isKnownSituation = (situation: unknown): situation is StorageRootSituation =>
	typeof situation === 'string' && situation in situationLabelKeys;

const isFiniteNumber = (candidate: unknown): candidate is number =>
	typeof candidate === 'number' && Number.isFinite(candidate);

const useRootFactQuery = <TFact,>(
	rootId: number,
	factName: string,
	fetchFact: (id: number) => Promise<TFact>
) =>
	useQuery({
		queryKey: ['storage-roots', rootId, factName],
		queryFn: () => fetchFact(rootId),
		staleTime: settingsStaleTimeMs,
		refetchOnWindowFocus: false,
		retry: false,
	});

type FactSlotProps<TFact> = {
	query: UseQueryResult<TFact>;
	isValid: (fact: TFact | undefined) => fact is TFact;
	fallbackErrorKey: string;
	children: (fact: TFact) => ReactNode;
};

const FactSlot = <TFact,>({ query, isValid, fallbackErrorKey, children }: FactSlotProps<TFact>) => {
	const { t } = useI18n();
	if (query.isLoading) {
		return <CircularProgress size={12} aria-label={t('LOADING')} />;
	}
	if (query.isError || !isValid(query.data)) {
		return (
			<span className={styles.factError}>
				{extractBackendErrorMessage(query.error) ?? t(fallbackErrorKey)}
			</span>
		);
	}
	return <>{children(query.data)}</>;
};

const isSituationFact = (fact: unknown): fact is StorageRootSituationDto =>
	isKnownSituation((fact as Partial<StorageRootSituationDto> | undefined)?.situation);

const isIndexedItemsFact = (fact: unknown): fact is StorageRootIndexedItemsDto => {
	const candidate = fact as Partial<StorageRootIndexedItemsDto> | undefined;
	return isFiniteNumber(candidate?.files) && isFiniteNumber(candidate?.folders);
};

const isVolumeSpaceFact = (fact: unknown): fact is StorageRootVolumeSpaceDto => {
	const candidate = fact as Partial<StorageRootVolumeSpaceDto> | undefined;
	return (
		isFiniteNumber(candidate?.total_bytes) &&
		isFiniteNumber(candidate?.available_bytes) &&
		isFiniteNumber(candidate?.used_bytes)
	);
};

const StorageRootFacts = ({ rootId }: StorageRootFactsProps) => {
	const { t } = useI18n();
	const situationQuery = useRootFactQuery(rootId, 'situation', getStorageRootSituation);
	const indexedItemsQuery = useRootFactQuery(rootId, 'indexed-items', getStorageRootIndexedItems);
	const volumeSpaceQuery = useRootFactQuery(rootId, 'volume-space', getStorageRootVolumeSpace);

	return (
		<div className={styles.facts}>
			<FactSlot
				query={situationQuery}
				isValid={isSituationFact}
				fallbackErrorKey="SETTINGS_STORAGE_ROOTS_SITUATION_ERROR"
			>
				{({ situation }) => (
					<Chip
						size="small"
						color={situationColors[situation]}
						label={t(situationLabelKeys[situation])}
					/>
				)}
			</FactSlot>
			<FactSlot
				query={indexedItemsQuery}
				isValid={isIndexedItemsFact}
				fallbackErrorKey="SETTINGS_STORAGE_ROOTS_ITEMS_ERROR"
			>
				{({ files, folders }) => (
					<span>
						{t('SETTINGS_STORAGE_ROOTS_ITEMS', {
							files: String(files),
							folders: String(folders),
						})}
					</span>
				)}
			</FactSlot>
			<FactSlot
				query={volumeSpaceQuery}
				isValid={isVolumeSpaceFact}
				fallbackErrorKey="SETTINGS_STORAGE_ROOTS_SPACE_ERROR"
			>
				{(volumeSpace) => (
					<span>
						{t('SETTINGS_STORAGE_ROOTS_SPACE', {
							used: formatSize(volumeSpace.used_bytes),
							available: formatSize(volumeSpace.available_bytes),
							total: formatSize(volumeSpace.total_bytes),
						})}
					</span>
				)}
			</FactSlot>
		</div>
	);
};

export default StorageRootFacts;
