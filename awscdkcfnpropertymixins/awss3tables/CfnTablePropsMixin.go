package awss3tables

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awss3tables/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a new table associated with the given namespace in a table bucket.
//
// For more information, see [Creating an Amazon S3 table](https://docs.aws.amazon.com/AmazonS3/latest/userguide/s3-tables-create.html) in the *Amazon Simple Storage Service User Guide* .
//
// - **Permissions** - - You must have the `s3tables:CreateTable` permission to use this operation.
// - If you use this operation with the optional `metadata` request parameter you must have the `s3tables:PutTableData` permission.
// - If you use this operation with the optional `encryptionConfiguration` request parameter you must have the `s3tables:PutTableEncryption` permission.
//
// > Additionally, If you choose SSE-KMS encryption you must grant the S3 Tables maintenance principal access to your KMS key. For more information, see [Permissions requirements for S3 Tables SSE-KMS encryption](https://docs.aws.amazon.com/AmazonS3/latest/userguide/s3-tables-kms-permissions.html) .
// - **Cloud Development Kit** - To use S3 Tables AWS CDK constructs, add the `@aws-cdk/aws-s3tables-alpha` dependency with one of the following options:
//
// - NPM: `npm i @aws-cdk/aws-s3tables-alpha`
// - Yarn: `yarn add @aws-cdk/aws-s3tables-alpha`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3tables as s3tables } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   declare const type: any;
//   const cfnTablePropsMixin = new s3tables.CfnTablePropsMixin({
//     compaction: {
//       status: 'status',
//       targetFileSizeMb: 123,
//     },
//     icebergMetadata: {
//       icebergPartitionSpec: {
//         fields: [{
//           fieldId: 123,
//           name: 'name',
//           sourceId: 123,
//           transform: 'transform',
//         }],
//         specId: 123,
//       },
//       icebergSchema: {
//         schemaFieldList: [{
//           id: 123,
//           name: 'name',
//           required: false,
//           type: 'type',
//         }],
//       },
//       icebergSchemaV2: {
//         identifierFieldIds: [123],
//         schemaId: 123,
//         schemaV2FieldList: [{
//           doc: 'doc',
//           id: 123,
//           name: 'name',
//           required: false,
//           type: type,
//         }],
//         schemaV2FieldType: 'schemaV2FieldType',
//       },
//       icebergSortOrder: {
//         fields: [{
//           direction: 'direction',
//           nullOrder: 'nullOrder',
//           sourceId: 123,
//           transform: 'transform',
//         }],
//         orderId: 123,
//       },
//       tableProperties: {
//         tablePropertiesKey: 'tableProperties',
//       },
//     },
//     namespace: 'namespace',
//     openTableFormat: 'openTableFormat',
//     snapshotManagement: {
//       maxSnapshotAgeHours: 123,
//       minSnapshotsToKeep: 123,
//       status: 'status',
//     },
//     storageClassConfiguration: {
//       storageClass: 'storageClass',
//     },
//     tableBucketArn: 'tableBucketArn',
//     tableName: 'tableName',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     withoutMetadata: 'withoutMetadata',
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-table.html
//
type CfnTablePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnTableMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnTablePropsMixin
type jsiiProxy_CfnTablePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnTablePropsMixin) Props() *CfnTableMixinProps {
	var returns *CfnTableMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnTablePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::S3Tables::Table`.
func NewCfnTablePropsMixin(props *CfnTableMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnTablePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnTablePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnTablePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::S3Tables::Table`.
func NewCfnTablePropsMixin_Override(c CfnTablePropsMixin, props *CfnTableMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnTablePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnTablePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnTablePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnTablePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnTablePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

