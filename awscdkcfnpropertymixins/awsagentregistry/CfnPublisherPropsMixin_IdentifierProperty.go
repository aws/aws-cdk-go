package awsagentregistry


// The identifier value.
//
// Exactly one member is set.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   identifierProperty := &IdentifierProperty{
//   	Domain: jsii.String("domain"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-publisher-identifier.html
//
type CfnPublisherPropsMixin_IdentifierProperty struct {
	// The fully qualified domain name (RFC 1035/1123) with at least two labels, in lowercase.
	//
	// The service stores domain names in lowercase, so specify the value in lowercase to avoid drift.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-publisher-identifier.html#cfn-agentregistry-publisher-identifier-domain
	//
	Domain *string `field:"optional" json:"domain" yaml:"domain"`
}

