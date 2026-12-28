package cloudassemblyschema


// Symlink following strategy for file assets.
//
// In the future, if we ever decide that it's worth it to ZIP symlinks as-is (only for use
// on instances or inside containers), we can add that here. Not implemented yet.
type FileAssetSymlinks string

const (
	// Follow symlinks when processing the given path.
	//
	// For asset bundles that are extracted into S3, symlinks must be followed because there is
	// otherwise no meaningful way to represent symlinks in S3.
	FileAssetSymlinks_FOLLOW_ALL FileAssetSymlinks = "FOLLOW_ALL"
	// Follow symlinks that point inside the base directory, but throw if any symlinks pointing outside it are encountered.
	FileAssetSymlinks_FOLLOW_INTERNAL_REJECT_EXTERNAL FileAssetSymlinks = "FOLLOW_INTERNAL_REJECT_EXTERNAL"
)

