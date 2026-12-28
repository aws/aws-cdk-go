package awsbackupexternal


// Target configuration for NAS filesystem targets.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   nasFilesystemTargetConfigurationProperty := &NasFilesystemTargetConfigurationProperty{
//   	AllowUnencryptedDataTransfer: jsii.Boolean(false),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-nasfilesystemtargetconfiguration.html
//
type CfnResourceTargetPropsMixin_NasFilesystemTargetConfigurationProperty struct {
	// Whether to allow unencrypted data transfer when backing up the filesystem.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-nasfilesystemtargetconfiguration.html#cfn-backupexternal-resourcetarget-nasfilesystemtargetconfiguration-allowunencrypteddatatransfer
	//
	AllowUnencryptedDataTransfer interface{} `field:"optional" json:"allowUnencryptedDataTransfer" yaml:"allowUnencryptedDataTransfer"`
}

