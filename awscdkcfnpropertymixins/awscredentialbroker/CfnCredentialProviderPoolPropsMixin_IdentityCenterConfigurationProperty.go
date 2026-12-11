package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   identityCenterConfigurationProperty := &IdentityCenterConfigurationProperty{
//   	IdcInstanceArn: jsii.String("idcInstanceArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialproviderpool-identitycenterconfiguration.html
//
type CfnCredentialProviderPoolPropsMixin_IdentityCenterConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialproviderpool-identitycenterconfiguration.html#cfn-credentialbroker-credentialproviderpool-identitycenterconfiguration-idcinstancearn
	//
	IdcInstanceArn *string `field:"optional" json:"idcInstanceArn" yaml:"idcInstanceArn"`
}

