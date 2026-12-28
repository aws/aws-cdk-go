package awsworkspacesweb

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsworkspacesweb/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The session logger resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspacesweb as workspacesweb } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const all: any;
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnSessionLoggerPropsMixin = new workspacesweb.CfnSessionLoggerPropsMixin({
//     additionalEncryptionContext: {
//       additionalEncryptionContextKey: 'additionalEncryptionContext',
//     },
//     customerManagedKey: 'customerManagedKey',
//     displayName: 'displayName',
//     eventFilter: {
//       all: all,
//       include: ['include'],
//     },
//     logConfiguration: {
//       s3: {
//         bucket: 'bucket',
//         bucketOwner: 'bucketOwner',
//         folderStructure: 'folderStructure',
//         keyPrefix: 'keyPrefix',
//         logFileFormat: 'logFileFormat',
//       },
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-sessionlogger.html
//
type CfnSessionLoggerPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnSessionLoggerMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnSessionLoggerPropsMixin
type jsiiProxy_CfnSessionLoggerPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnSessionLoggerPropsMixin) Props() *CfnSessionLoggerMixinProps {
	var returns *CfnSessionLoggerMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSessionLoggerPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::WorkSpacesWeb::SessionLogger`.
func NewCfnSessionLoggerPropsMixin(props *CfnSessionLoggerMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnSessionLoggerPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnSessionLoggerPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnSessionLoggerPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_workspacesweb.CfnSessionLoggerPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::WorkSpacesWeb::SessionLogger`.
func NewCfnSessionLoggerPropsMixin_Override(c CfnSessionLoggerPropsMixin, props *CfnSessionLoggerMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_workspacesweb.CfnSessionLoggerPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnSessionLoggerPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnSessionLoggerPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_workspacesweb.CfnSessionLoggerPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnSessionLoggerPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_workspacesweb.CfnSessionLoggerPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnSessionLoggerPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnSessionLoggerPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

