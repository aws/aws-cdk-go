package cloudassemblyschema


// Definitions for the asset manifest.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var assumeRoleAdditionalOptions interface{}
//
//   assetManifest := &AssetManifest{
//   	Version: jsii.String("version"),
//
//   	// the properties below are optional
//   	DockerImages: map[string]DockerImageAsset{
//   		"dockerImagesKey": &DockerImageAsset{
//   			Destinations: map[string]DockerImageDestination{
//   				"destinationsKey": &DockerImageDestination{
//   					ImageTag: jsii.String("imageTag"),
//   					RepositoryName: jsii.String("repositoryName"),
//
//   					// the properties below are optional
//   					AssumeRoleAdditionalOptions: map[string]interface{}{
//   						"assumeRoleAdditionalOptionsKey": assumeRoleAdditionalOptions,
//   					},
//   					AssumeRoleArn: jsii.String("assumeRoleArn"),
//   					AssumeRoleExternalId: jsii.String("assumeRoleExternalId"),
//   					Region: jsii.String("region"),
//   				},
//   			},
//   			Source: &DockerImageSource{
//   				CacheDisabled: jsii.Boolean(false),
//   				CacheFrom: &[]DockerCacheOption{
//   					&DockerCacheOption{
//   						Type: jsii.String("type"),
//
//   						// the properties below are optional
//   						Params: map[string]*string{
//   							"paramsKey": jsii.String("params"),
//   						},
//   					},
//   				},
//   				CacheTo: &DockerCacheOption{
//   					Type: jsii.String("type"),
//
//   					// the properties below are optional
//   					Params: map[string]*string{
//   						"paramsKey": jsii.String("params"),
//   					},
//   				},
//   				Directory: jsii.String("directory"),
//   				DockerBuildArgs: map[string]*string{
//   					"dockerBuildArgsKey": jsii.String("dockerBuildArgs"),
//   				},
//   				DockerBuildContexts: map[string]*string{
//   					"dockerBuildContextsKey": jsii.String("dockerBuildContexts"),
//   				},
//   				DockerBuildSecrets: map[string]*string{
//   					"dockerBuildSecretsKey": jsii.String("dockerBuildSecrets"),
//   				},
//   				DockerBuildSsh: jsii.String("dockerBuildSsh"),
//   				DockerBuildTarget: jsii.String("dockerBuildTarget"),
//   				DockerFile: jsii.String("dockerFile"),
//   				DockerOutputs: &[]*string{
//   					jsii.String("dockerOutputs"),
//   				},
//   				Executable: &[]*string{
//   					jsii.String("executable"),
//   				},
//   				NetworkMode: jsii.String("networkMode"),
//   				Platform: jsii.String("platform"),
//   			},
//
//   			// the properties below are optional
//   			DisplayName: jsii.String("displayName"),
//   		},
//   	},
//   	Files: map[string]FileAsset{
//   		"filesKey": &FileAsset{
//   			Destinations: map[string]FileDestination{
//   				"destinationsKey": &FileDestination{
//   					BucketName: jsii.String("bucketName"),
//   					ObjectKey: jsii.String("objectKey"),
//
//   					// the properties below are optional
//   					AssumeRoleAdditionalOptions: map[string]interface{}{
//   						"assumeRoleAdditionalOptionsKey": assumeRoleAdditionalOptions,
//   					},
//   					AssumeRoleArn: jsii.String("assumeRoleArn"),
//   					AssumeRoleExternalId: jsii.String("assumeRoleExternalId"),
//   					Region: jsii.String("region"),
//   				},
//   			},
//   			Source: &FileSource{
//   				Executable: &[]*string{
//   					jsii.String("executable"),
//   				},
//   				Packaging: awscdk.Cloud_assembly_schema.FileAssetPackaging_FILE,
//   				Path: jsii.String("path"),
//   				Symlinks: awscdk.*Cloud_assembly_schema.FileAssetSymlinks_FOLLOW_ALL,
//   			},
//
//   			// the properties below are optional
//   			DisplayName: jsii.String("displayName"),
//   		},
//   	},
//   }
//
type AssetManifest struct {
	// Version of the manifest.
	Version *string `field:"required" json:"version" yaml:"version"`
	// The Docker image assets in this manifest.
	// Default: - No Docker images.
	//
	DockerImages *map[string]*DockerImageAsset `field:"optional" json:"dockerImages" yaml:"dockerImages"`
	// The file assets in this manifest.
	// Default: - No files.
	//
	Files *map[string]*FileAsset `field:"optional" json:"files" yaml:"files"`
}

