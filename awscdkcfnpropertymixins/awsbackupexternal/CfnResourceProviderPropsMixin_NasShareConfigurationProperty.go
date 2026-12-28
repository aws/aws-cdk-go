package awsbackupexternal


// Provider configuration for a NAS share resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   nasShareConfigurationProperty := &NasShareConfigurationProperty{
//   	Protocol: jsii.String("protocol"),
//   	SharePath: jsii.String("sharePath"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-nasshareconfiguration.html
//
type CfnResourceProviderPropsMixin_NasShareConfigurationProperty struct {
	// The protocol used to connect to the NAS share.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-nasshareconfiguration.html#cfn-backupexternal-resourceprovider-nasshareconfiguration-protocol
	//
	Protocol *string `field:"optional" json:"protocol" yaml:"protocol"`
	// NAS share path (e.g. "10.0.0.1:/nfs_share" or "//10.0.0.1/smb_share").
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-nasshareconfiguration.html#cfn-backupexternal-resourceprovider-nasshareconfiguration-sharepath
	//
	SharePath *string `field:"optional" json:"sharePath" yaml:"sharePath"`
}

