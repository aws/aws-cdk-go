package awsredshiftserverless

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsredshiftserverless/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// A collection of database objects and users.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_redshiftserverless as redshiftserverless } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   declare const namespaceResourcePolicy: any;
//   const cfnNamespacePropsMixin = new redshiftserverless.CfnNamespacePropsMixin({
//     adminPasswordSecretKmsKeyId: 'adminPasswordSecretKmsKeyId',
//     adminUsername: 'adminUsername',
//     adminUserPassword: 'adminUserPassword',
//     dbName: 'dbName',
//     defaultIamRoleArn: 'defaultIamRoleArn',
//     finalSnapshotName: 'finalSnapshotName',
//     finalSnapshotRetentionPeriod: 123,
//     iamRoles: ['iamRoles'],
//     kmsKeyId: 'kmsKeyId',
//     logExports: ['logExports'],
//     manageAdminPassword: false,
//     namespaceName: 'namespaceName',
//     namespaceResourcePolicy: namespaceResourcePolicy,
//     redshiftIdcApplicationArn: 'redshiftIdcApplicationArn',
//     snapshotCopyConfigurations: [{
//       destinationKmsKeyId: 'destinationKmsKeyId',
//       destinationRegion: 'destinationRegion',
//       snapshotRetentionPeriod: 123,
//     }],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-redshiftserverless-namespace.html
//
type CfnNamespacePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnNamespaceMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnNamespacePropsMixin
type jsiiProxy_CfnNamespacePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnNamespacePropsMixin) Props() *CfnNamespaceMixinProps {
	var returns *CfnNamespaceMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnNamespacePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::RedshiftServerless::Namespace`.
func NewCfnNamespacePropsMixin(props *CfnNamespaceMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnNamespacePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnNamespacePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnNamespacePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_redshiftserverless.CfnNamespacePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::RedshiftServerless::Namespace`.
func NewCfnNamespacePropsMixin_Override(c CfnNamespacePropsMixin, props *CfnNamespaceMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_redshiftserverless.CfnNamespacePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnNamespacePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnNamespacePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_redshiftserverless.CfnNamespacePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnNamespacePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_redshiftserverless.CfnNamespacePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnNamespacePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnNamespacePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

