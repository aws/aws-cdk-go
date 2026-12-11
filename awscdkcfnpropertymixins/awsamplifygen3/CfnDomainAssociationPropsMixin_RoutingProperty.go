package awsamplifygen3


// Where requests for the domain go.
//
// Specify exactly one of Alias and Redirect.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   routingProperty := &RoutingProperty{
//   	Alias: &AliasRoutingProperty{
//   		AliasArn: jsii.String("aliasArn"),
//   	},
//   	Redirect: &RedirectRoutingProperty{
//   		StatusCode: jsii.String("statusCode"),
//   		TargetUrl: jsii.String("targetUrl"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-domainassociation-routing.html
//
type CfnDomainAssociationPropsMixin_RoutingProperty struct {
	// Routes the domain to an alias of an environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-domainassociation-routing.html#cfn-amplifygen3-domainassociation-routing-alias
	//
	Alias interface{} `field:"optional" json:"alias" yaml:"alias"`
	// Redirects requests for the domain to a URL.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-domainassociation-routing.html#cfn-amplifygen3-domainassociation-routing-redirect
	//
	Redirect interface{} `field:"optional" json:"redirect" yaml:"redirect"`
}

