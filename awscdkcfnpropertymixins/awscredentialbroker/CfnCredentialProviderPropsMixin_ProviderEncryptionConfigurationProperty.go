package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var inheritFromPool interface{}
//
//   providerEncryptionConfigurationProperty := &ProviderEncryptionConfigurationProperty{
//   	CustomerManaged: &CustomerManagedEncryptionProperty{
//   		KmsKeyIdentifier: jsii.String("kmsKeyIdentifier"),
//   	},
//   	InheritFromPool: inheritFromPool,
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-providerencryptionconfiguration.html
//
type CfnCredentialProviderPropsMixin_ProviderEncryptionConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-providerencryptionconfiguration.html#cfn-credentialbroker-credentialprovider-providerencryptionconfiguration-customermanaged
	//
	CustomerManaged interface{} `field:"optional" json:"customerManaged" yaml:"customerManaged"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-providerencryptionconfiguration.html#cfn-credentialbroker-credentialprovider-providerencryptionconfiguration-inheritfrompool
	//
	InheritFromPool interface{} `field:"optional" json:"inheritFromPool" yaml:"inheritFromPool"`
}

