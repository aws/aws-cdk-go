package awsbedrockagentcore


// Filesystem configuration for the runtime.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   filesystemConfigurationProperty := &FilesystemConfigurationProperty{
//   	CapacityProviderVolume: &CapacityProviderVolumeConfigurationProperty{
//   		MountPath: jsii.String("mountPath"),
//   		VolumeName: jsii.String("volumeName"),
//   	},
//   	EfsAccessPoint: &EfsAccessPointConfigurationProperty{
//   		AccessPointArn: jsii.String("accessPointArn"),
//   		MountPath: jsii.String("mountPath"),
//   	},
//   	S3BucketMount: &S3BucketMountConfigurationProperty{
//   		Bucket: jsii.String("bucket"),
//   		MountPath: jsii.String("mountPath"),
//
//   		// the properties below are optional
//   		Prefix: jsii.String("prefix"),
//   		S3BucketOwner: jsii.String("s3BucketOwner"),
//   		S3BucketRegion: jsii.String("s3BucketRegion"),
//   	},
//   	S3FilesAccessPoint: &S3FilesAccessPointConfigurationProperty{
//   		AccessPointArn: jsii.String("accessPointArn"),
//   		MountPath: jsii.String("mountPath"),
//   	},
//   	SessionStorage: &SessionStorageConfigurationProperty{
//   		MountPath: jsii.String("mountPath"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-filesystemconfiguration.html
//
type CfnRuntime_FilesystemConfigurationProperty struct {
	// Configuration for a CapacityProvider-managed volume to mount into the agent runtime.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-filesystemconfiguration.html#cfn-bedrockagentcore-runtime-filesystemconfiguration-capacityprovidervolume
	//
	CapacityProviderVolume interface{} `field:"optional" json:"capacityProviderVolume" yaml:"capacityProviderVolume"`
	// Configuration for EFS access point filesystem.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-filesystemconfiguration.html#cfn-bedrockagentcore-runtime-filesystemconfiguration-efsaccesspoint
	//
	EfsAccessPoint interface{} `field:"optional" json:"efsAccessPoint" yaml:"efsAccessPoint"`
	// Configuration for mounting an S3 bucket into the session with Mountpoint for Amazon S3.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-filesystemconfiguration.html#cfn-bedrockagentcore-runtime-filesystemconfiguration-s3bucketmount
	//
	S3BucketMount interface{} `field:"optional" json:"s3BucketMount" yaml:"s3BucketMount"`
	// Configuration for S3 Files access point filesystem.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-filesystemconfiguration.html#cfn-bedrockagentcore-runtime-filesystemconfiguration-s3filesaccesspoint
	//
	S3FilesAccessPoint interface{} `field:"optional" json:"s3FilesAccessPoint" yaml:"s3FilesAccessPoint"`
	// Configuration for session storage.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-filesystemconfiguration.html#cfn-bedrockagentcore-runtime-filesystemconfiguration-sessionstorage
	//
	SessionStorage interface{} `field:"optional" json:"sessionStorage" yaml:"sessionStorage"`
}

