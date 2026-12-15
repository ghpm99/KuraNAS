package queries

import (
	_ "embed"
)

//go:embed insert_file.sql
var InsertFileQuery string

//go:embed get_file_by_id.sql
var GetFileByIDQuery string

//go:embed get_files_by_name_and_path.sql
var GetFilesByNameAndPathQuery string

//go:embed get_children_by_parent_path.sql
var GetChildrenByParentPathQuery string

//go:embed get_starred_children_by_parent_path.sql
var GetStarredChildrenByParentPathQuery string

//go:embed get_recent_children_by_parent_path.sql
var GetRecentChildrenByParentPathQuery string

//go:embed get_files_by_path.sql
var GetFilesByPathQuery string

//go:embed get_active_files.sql
var GetActiveFilesQuery string

//go:embed get_files_by_path_prefix.sql
var GetFilesByPathPrefixQuery string

//go:embed get_file_stat_by_path.sql
var GetFileStatByPathQuery string

//go:embed toggle_file_starred.sql
var ToggleFileStarredQuery string

//go:embed set_file_starred.sql
var SetFileStarredQuery string

//go:embed set_files_starred.sql
var SetFilesStarredQuery string

//go:embed update_file.sql
var UpdateFileQuery string

//go:embed get_children_counts_by_parent_paths.sql
var GetChildrenCountsByParentPathsQuery string

//go:embed update_descendant_paths.sql
var UpdateDescendantPathsQuery string

//go:embed mark_deleted_subtree.sql
var MarkDeletedSubtreeQuery string

//go:embed restore_subtree.sql
var RestoreSubtreeQuery string

//go:embed delete_deleted_subtree.sql
var DeleteDeletedSubtreeQuery string

//go:embed delete_recent_file.sql
var DeleteRecentFileQuery string

//go:embed upsert_recent_file.sql
var UpsertRecentFileQuery string

//go:embed get_recent_by_file_id.sql
var GetRecentByFileIDQuery string

//go:embed count_by_type.sql
var CountByTypeQuery string

//go:embed total_space_used.sql
var TotalSpaceUsedQuery string

//go:embed count_by_format.sql
var CountByFormatQuery string

//go:embed top_files_by_size.sql
var TopFilesBySizeQuery string

//go:embed top_files_by_size_page.sql
var TopFilesBySizePageQuery string

//go:embed get_duplicate_files.sql
var GetDuplicateFilesQuery string

//go:embed delete_file_by_id.sql
var DeleteFileByIDQuery string

//go:embed get_children_by_parent_path_sorted_by_name_asc.sql
var GetChildrenSortedByNameAscQuery string

//go:embed get_children_by_parent_path_sorted_by_name_desc.sql
var GetChildrenSortedByNameDescQuery string

//go:embed get_children_by_parent_path_sorted_by_size_asc.sql
var GetChildrenSortedBySizeAscQuery string

//go:embed get_children_by_parent_path_sorted_by_size_desc.sql
var GetChildrenSortedBySizeDescQuery string

//go:embed get_children_by_parent_path_sorted_by_updated_at_asc.sql
var GetChildrenSortedByUpdatedAtAscQuery string

//go:embed get_children_by_parent_path_sorted_by_updated_at_desc.sql
var GetChildrenSortedByUpdatedAtDescQuery string

//go:embed get_children_by_parent_path_sorted_by_created_at_asc.sql
var GetChildrenSortedByCreatedAtAscQuery string

//go:embed get_children_by_parent_path_sorted_by_created_at_desc.sql
var GetChildrenSortedByCreatedAtDescQuery string

//go:embed count_starred_files_by_kind.sql
var CountStarredFilesByKindQuery string

//go:embed get_starred_files.sql
var GetStarredFilesQuery string

//go:embed get_starred_files_sorted_by_starred_at.sql
var GetStarredFilesSortedByStarredAtQuery string

//go:embed get_recently_accessed_files.sql
var GetRecentlyAccessedFilesQuery string

//go:embed get_recently_changed_files.sql
var GetRecentlyChangedFilesQuery string

//go:embed get_active_file_by_path_or_physical_path.sql
var GetActiveFileByPathOrPhysicalPathQuery string

//go:embed get_active_files_by_paths.sql
var GetActiveFilesByPathsQuery string

//go:embed search_select.sql
var SearchSelectQuery string

//go:embed search_filter_name_terms.sql
var SearchFilterNameTermsQuery string

//go:embed search_scope_descendants.sql
var SearchScopeDescendantsQuery string

//go:embed search_scope_children.sql
var SearchScopeChildrenQuery string

//go:embed search_filter_kind_folder.sql
var SearchFilterKindFolderQuery string

//go:embed search_filter_kind_format.sql
var SearchFilterKindFormatQuery string

//go:embed search_filter_kind_other.sql
var SearchFilterKindOtherQuery string

//go:embed search_filter_modified_from.sql
var SearchFilterModifiedFromQuery string

//go:embed search_filter_modified_before.sql
var SearchFilterModifiedBeforeQuery string

//go:embed search_filter_min_size.sql
var SearchFilterMinSizeQuery string

//go:embed search_filter_max_size.sql
var SearchFilterMaxSizeQuery string

//go:embed search_filter_tier_hot.sql
var SearchFilterTierHotQuery string

//go:embed search_filter_tier_cold.sql
var SearchFilterTierColdQuery string

//go:embed search_filter_starred.sql
var SearchFilterStarredQuery string

//go:embed search_order_relevance.sql
var SearchOrderRelevanceQuery string

//go:embed search_order_name_asc.sql
var SearchOrderNameAscQuery string

//go:embed search_order_name_desc.sql
var SearchOrderNameDescQuery string

//go:embed search_order_size_asc.sql
var SearchOrderSizeAscQuery string

//go:embed search_order_size_desc.sql
var SearchOrderSizeDescQuery string

//go:embed search_order_modified_asc.sql
var SearchOrderModifiedAscQuery string

//go:embed search_order_modified_desc.sql
var SearchOrderModifiedDescQuery string

//go:embed search_page.sql
var SearchPageQuery string

//go:embed get_folder_stats.sql
var GetFolderStatsQuery string

//go:embed get_download_selection_summary.sql
var GetDownloadSelectionSummaryQuery string

//go:embed get_paths_by_file_ids.sql
var GetPathsByFileIDsQuery string
