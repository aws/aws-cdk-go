package cloudassemblyschema


// A file asset.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var assumeRoleAdditionalOptions interface{}
//
//   fileAsset := &FileAsset{
//   	Destinations: map[string]FileDestination{
//   		"destinationsKey": &FileDestination{
//   			BucketName: jsii.String("bucketName"),
//   			ObjectKey: jsii.String("objectKey"),
//
//   			// the properties below are optional
//   			AssumeRoleAdditionalOptions: map[string]interface{}{
//   				"assumeRoleAdditionalOptionsKey": assumeRoleAdditionalOptions,
//   			},
//   			AssumeRoleArn: jsii.String("assumeRoleArn"),
//   			AssumeRoleExternalId: jsii.String("assumeRoleExternalId"),
//   			Region: jsii.String("region"),
//   		},
//   	},
//   	Source: &FileSource{
//   		Executable: &[]*string{
//   			jsii.String("executable"),
//   		},
//   		Packaging: awscdk.Cloud_assembly_schema.FileAssetPackaging_FILE,
//   		Path: jsii.String("path"),
//   		Symlinks: awscdk.*Cloud_assembly_schema.FileAssetSymlinks_FOLLOW_ALL,
//   	},
//
//   	// the properties below are optional
//   	DisplayName: jsii.String("displayName"),
//   }
//
type FileAsset struct {
	// Destinations for this file asset.
	Destinations *map[string]*FileDestination `field:"required" json:"destinations" yaml:"destinations"`
	// Source description for file assets.
	Source *FileSource `field:"required" json:"source" yaml:"source"`
	// A display name for this asset.
	// Default: - The identifier will be used as the display name.
	//
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
}

