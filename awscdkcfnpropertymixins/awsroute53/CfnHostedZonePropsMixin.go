package awsroute53

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsroute53/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a new public or private hosted zone.
//
// You create records in a public hosted zone to define how you want to route traffic on the internet for a domain, such as example.com, and its subdomains (apex.example.com, acme.example.com). You create records in a private hosted zone to define how you want to route traffic for a domain and its subdomains within one or more Amazon Virtual Private Clouds (Amazon VPCs).
//
// > You can't convert a public hosted zone to a private hosted zone or vice versa. Instead, you must create a new hosted zone with the same name and create new resource record sets.
//
// For more information about charges for hosted zones, see [Amazon Route 53 Pricing](https://docs.aws.amazon.com/route53/pricing/) .
//
// Note the following:
//
// - You can't create a hosted zone for a top-level domain (TLD) such as .com.
// - If your domain is registered with a registrar other than Route 53, you must update the name servers with your registrar to make Route 53 the DNS service for the domain. For more information, see [Migrating DNS Service for an Existing Domain to Amazon Route 53](https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/MigratingDNS.html) in the *Amazon Route 53 Developer Guide* .
//
// When you submit a `CreateHostedZone` request, the initial status of the hosted zone is `PENDING` . For public hosted zones, this means that the NS and SOA records are not yet available on all Route 53 DNS servers. When the NS and SOA records are available, the status of the zone changes to `INSYNC` .
//
// The `CreateHostedZone` request requires the caller to have an `ec2:DescribeVpcs` permission.
//
// > When creating private hosted zones, the Amazon VPC must belong to the same partition where the hosted zone is created. A partition is a group of AWS Regions . Each AWS account is scoped to one partition.
// >
// > The following are the supported partitions:
// >
// > - `aws` - AWS Regions
// > - `aws-cn` - China Regions
// > - `aws-us-gov` - AWS GovCloud (US) Region
// >
// > For more information, see [Access Management](https://docs.aws.amazon.com/general/latest/gr/aws-arns-and-namespaces.html) in the *AWS General Reference* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnHostedZonePropsMixin := awscdkcfnpropertymixins.Aws_route53.NewCfnHostedZonePropsMixin(&CfnHostedZoneMixinProps{
//   	DelegationSetId: jsii.String("delegationSetId"),
//   	HostedZoneConfig: &HostedZoneConfigProperty{
//   		Comment: jsii.String("comment"),
//   		HostedZoneTier: jsii.String("hostedZoneTier"),
//   	},
//   	HostedZoneFeatures: &HostedZoneFeaturesProperty{
//   		ChangeGuardrails: &[]interface{}{
//   			&ChangeGuardrailProperty{
//   				Name: jsii.String("name"),
//   				Status: jsii.String("status"),
//   			},
//   		},
//   		ChangeHistory: &ChangeHistoryProperty{
//   			RetentionStartsAt: jsii.String("retentionStartsAt"),
//   			Status: jsii.String("status"),
//   		},
//   		EnableAcceleratedRecovery: jsii.Boolean(false),
//   		EnablePublicDnsFallback: jsii.Boolean(false),
//   	},
//   	HostedZoneTags: &[]HostedZoneTagProperty{
//   		&HostedZoneTagProperty{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	Name: jsii.String("name"),
//   	QueryLoggingConfig: &QueryLoggingConfigProperty{
//   		CloudWatchLogsLogGroupArn: jsii.String("cloudWatchLogsLogGroupArn"),
//   	},
//   	Vpcs: &[]interface{}{
//   		&VPCProperty{
//   			VpcId: jsii.String("vpcId"),
//   			VpcRegion: jsii.String("vpcRegion"),
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53-hostedzone.html
//
type CfnHostedZonePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnHostedZoneMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnHostedZonePropsMixin
type jsiiProxy_CfnHostedZonePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnHostedZonePropsMixin) Props() *CfnHostedZoneMixinProps {
	var returns *CfnHostedZoneMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnHostedZonePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Route53::HostedZone`.
func NewCfnHostedZonePropsMixin(props *CfnHostedZoneMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnHostedZonePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnHostedZonePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnHostedZonePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_route53.CfnHostedZonePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Route53::HostedZone`.
func NewCfnHostedZonePropsMixin_Override(c CfnHostedZonePropsMixin, props *CfnHostedZoneMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_route53.CfnHostedZonePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnHostedZonePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnHostedZonePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_route53.CfnHostedZonePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnHostedZonePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_route53.CfnHostedZonePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnHostedZonePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnHostedZonePropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

