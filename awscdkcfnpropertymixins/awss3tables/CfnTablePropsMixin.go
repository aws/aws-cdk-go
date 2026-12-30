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
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//   var type interface{}
//
//   cfnTablePropsMixin := awscdkcfnpropertymixins.Aws_s3tables.NewCfnTablePropsMixin(&CfnTableMixinProps{
//   	Compaction: &CompactionProperty{
//   		Status: jsii.String("status"),
//   		TargetFileSizeMb: jsii.Number(123),
//   	},
//   	IcebergMetadata: &IcebergMetadataProperty{
//   		IcebergPartitionSpec: &IcebergPartitionSpecProperty{
//   			Fields: &[]interface{}{
//   				&IcebergPartitionFieldProperty{
//   					FieldId: jsii.Number(123),
//   					Name: jsii.String("name"),
//   					SourceId: jsii.Number(123),
//   					Transform: jsii.String("transform"),
//   				},
//   			},
//   			SpecId: jsii.Number(123),
//   		},
//   		IcebergSchema: &IcebergSchemaProperty{
//   			SchemaFieldList: &[]interface{}{
//   				&SchemaFieldProperty{
//   					Id: jsii.Number(123),
//   					Name: jsii.String("name"),
//   					Required: jsii.Boolean(false),
//   					Type: jsii.String("type"),
//   				},
//   			},
//   		},
//   		IcebergSchemaV2: &IcebergSchemaV2Property{
//   			IdentifierFieldIds: &[]interface{}{
//   				jsii.Number(123),
//   			},
//   			SchemaId: jsii.Number(123),
//   			SchemaV2FieldList: &[]interface{}{
//   				&SchemaV2FieldProperty{
//   					Doc: jsii.String("doc"),
//   					Id: jsii.Number(123),
//   					Name: jsii.String("name"),
//   					Required: jsii.Boolean(false),
//   					Type: type,
//   				},
//   			},
//   			SchemaV2FieldType: jsii.String("schemaV2FieldType"),
//   		},
//   		IcebergSortOrder: &IcebergSortOrderProperty{
//   			Fields: &[]interface{}{
//   				&IcebergSortFieldProperty{
//   					Direction: jsii.String("direction"),
//   					NullOrder: jsii.String("nullOrder"),
//   					SourceId: jsii.Number(123),
//   					Transform: jsii.String("transform"),
//   				},
//   			},
//   			OrderId: jsii.Number(123),
//   		},
//   		TableProperties: map[string]*string{
//   			"tablePropertiesKey": jsii.String("tableProperties"),
//   		},
//   	},
//   	Namespace: jsii.String("namespace"),
//   	OpenTableFormat: jsii.String("openTableFormat"),
//   	SnapshotManagement: &SnapshotManagementProperty{
//   		MaxSnapshotAgeHours: jsii.Number(123),
//   		MinSnapshotsToKeep: jsii.Number(123),
//   		Status: jsii.String("status"),
//   	},
//   	StorageClassConfiguration: &StorageClassConfigurationProperty{
//   		StorageClass: jsii.String("storageClass"),
//   	},
//   	TableBucketArn: jsii.String("tableBucketArn"),
//   	TableName: jsii.String("tableName"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	WithoutMetadata: jsii.String("withoutMetadata"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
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

