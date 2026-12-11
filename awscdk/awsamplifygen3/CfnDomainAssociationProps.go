package awsamplifygen3

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnDomainAssociation`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnDomainAssociationProps := &CfnDomainAssociationProps{
//   	AppName: jsii.String("appName"),
//   	DnsManagementType: jsii.String("dnsManagementType"),
//   	DomainName: jsii.String("domainName"),
//   	Routing: &RoutingProperty{
//   		Alias: &AliasRoutingProperty{
//   			AliasArn: jsii.String("aliasArn"),
//   		},
//   		Redirect: &RedirectRoutingProperty{
//   			StatusCode: jsii.String("statusCode"),
//   			TargetUrl: jsii.String("targetUrl"),
//   		},
//   	},
//
//   	// the properties below are optional
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-domainassociation.html
//
type CfnDomainAssociationProps struct {
	// The name of the app.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-domainassociation.html#cfn-amplifygen3-domainassociation-appname
	//
	AppName *string `field:"required" json:"appName" yaml:"appName"`
	// Who manages the domain's DNS records.
	//
	// ROUTE_53: the service creates them in a Route 53 hosted zone of the account. MANUAL: the customer creates the records. NS_DELEGATION: the service creates a hosted zone and the customer delegates the domain to its name servers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-domainassociation.html#cfn-amplifygen3-domainassociation-dnsmanagementtype
	//
	DnsManagementType *string `field:"required" json:"dnsManagementType" yaml:"dnsManagementType"`
	// The custom domain name.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-domainassociation.html#cfn-amplifygen3-domainassociation-domainname
	//
	DomainName *string `field:"required" json:"domainName" yaml:"domainName"`
	// Where requests for the domain go.
	//
	// Specify exactly one of Alias and Redirect.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-domainassociation.html#cfn-amplifygen3-domainassociation-routing
	//
	Routing interface{} `field:"required" json:"routing" yaml:"routing"`
	// Tags to apply to the resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-domainassociation.html#cfn-amplifygen3-domainassociation-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

