package awsamplifygen3


// Routes the domain to an alias of an environment.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   aliasRoutingProperty := &AliasRoutingProperty{
//   	AliasArn: jsii.String("aliasArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-domainassociation-aliasrouting.html
//
type CfnDomainAssociation_AliasRoutingProperty struct {
	// The ARN of the alias.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-domainassociation-aliasrouting.html#cfn-amplifygen3-domainassociation-aliasrouting-aliasarn
	//
	AliasArn *string `field:"required" json:"aliasArn" yaml:"aliasArn"`
}

