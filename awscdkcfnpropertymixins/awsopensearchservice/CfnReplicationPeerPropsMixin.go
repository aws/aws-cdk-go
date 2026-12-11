package awsopensearchservice

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsopensearchservice/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::OpenSearchService::ReplicationPeer.
//
// Replicates an Amazon OpenSearch Service domain to a peer domain, in the same or another Region. The domain named in DomainName becomes the primary when the resource is created; switchover and failover are performed outside CloudFormation and do not affect this resource. Creating and deleting the resource requires es:AddReplicationPeer and es:RemoveReplicationPeer on both the domain and the peer domain. After a failover the relationship is EJECTED on both domains (on the former primary once its Region is reachable again) and cannot be resumed. To replicate again, delete this resource, which removes the ejected relationship from both domains, then create a new ReplicationPeer with the new primary as DomainName, in a stack in that domain's Region; the new relationship is set up from scratch. Changing DomainName or PeerDomainArn in a single update fails while either domain is still in the existing relationship, because the replacement is added before the existing relationship is removed.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnReplicationPeerPropsMixin := awscdkcfnpropertymixins.Aws_opensearchservice.NewCfnReplicationPeerPropsMixin(&CfnReplicationPeerMixinProps{
//   	DomainName: jsii.String("domainName"),
//   	PeerDomainArn: jsii.String("peerDomainArn"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchservice-replicationpeer.html
//
type CfnReplicationPeerPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnReplicationPeerMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnReplicationPeerPropsMixin
type jsiiProxy_CfnReplicationPeerPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnReplicationPeerPropsMixin) Props() *CfnReplicationPeerMixinProps {
	var returns *CfnReplicationPeerMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnReplicationPeerPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::OpenSearchService::ReplicationPeer`.
func NewCfnReplicationPeerPropsMixin(props *CfnReplicationPeerMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnReplicationPeerPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnReplicationPeerPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnReplicationPeerPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_opensearchservice.CfnReplicationPeerPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::OpenSearchService::ReplicationPeer`.
func NewCfnReplicationPeerPropsMixin_Override(c CfnReplicationPeerPropsMixin, props *CfnReplicationPeerMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_opensearchservice.CfnReplicationPeerPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnReplicationPeerPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnReplicationPeerPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_opensearchservice.CfnReplicationPeerPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnReplicationPeerPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_opensearchservice.CfnReplicationPeerPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnReplicationPeerPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnReplicationPeerPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

