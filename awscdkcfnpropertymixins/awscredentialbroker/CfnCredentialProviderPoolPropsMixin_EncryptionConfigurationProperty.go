package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var serviceManaged interface{}
//
//   encryptionConfigurationProperty := &EncryptionConfigurationProperty{
//   	CustomerManaged: &CustomerManagedEncryptionProperty{
//   		KmsKeyIdentifier: jsii.String("kmsKeyIdentifier"),
//   	},
//   	ServiceManaged: serviceManaged,
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialproviderpool-encryptionconfiguration.html
//
type CfnCredentialProviderPoolPropsMixin_EncryptionConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialproviderpool-encryptionconfiguration.html#cfn-credentialbroker-credentialproviderpool-encryptionconfiguration-customermanaged
	//
	CustomerManaged interface{} `field:"optional" json:"customerManaged" yaml:"customerManaged"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialproviderpool-encryptionconfiguration.html#cfn-credentialbroker-credentialproviderpool-encryptionconfiguration-servicemanaged
	//
	ServiceManaged interface{} `field:"optional" json:"serviceManaged" yaml:"serviceManaged"`
}

