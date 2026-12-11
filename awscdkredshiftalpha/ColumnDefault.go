package awscdkredshiftalpha

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkredshiftalpha/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

// A default for a column in a Redshift table.
//
// Example:
//   import "github.com/aws/aws-cdk-go/awscdkredshiftalpha"
//
//
//   awscdkredshiftalpha.NewTable(this, jsii.String("Table"), &TableProps{
//   	TableColumns: &[]Column{
//   		&Column{
//   			Name: jsii.String("status"),
//   			DataType: jsii.String("varchar(20)"),
//   			DefaultValue: awscdkredshiftalpha.ColumnDefault_Literal(jsii.String("it's new")),
//   		},
//   		&Column{
//   			Name: jsii.String("created"),
//   			DataType: jsii.String("timestamp"),
//   			DefaultValue: awscdkredshiftalpha.ColumnDefault_Unquoted(jsii.String("getdate()")),
//   		},
//   	},
//   	Cluster: cluster,
//   	DatabaseName: jsii.String("databaseName"),
//   })
//
// Experimental.
type ColumnDefault interface {
}

// The jsii proxy struct for ColumnDefault
type jsiiProxy_ColumnDefault struct {
	_ byte // padding
}

// Whether `x` is a ColumnDefault, also one made by another copy of this package.
// Experimental.
func ColumnDefault_IsColumnDefault(x interface{}) *bool {
	_init_.Initialize()

	if err := validateColumnDefault_IsColumnDefaultParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/aws-redshift-alpha.ColumnDefault",
		"isColumnDefault",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// A constant default, written to SQL as a quoted literal that Redshift converts to the column's type.
// Experimental.
func ColumnDefault_Literal(value *string) ColumnDefault {
	_init_.Initialize()

	if err := validateColumnDefault_LiteralParameters(value); err != nil {
		panic(err)
	}
	var returns ColumnDefault

	_jsii_.StaticInvoke(
		"@aws-cdk/aws-redshift-alpha.ColumnDefault",
		"literal",
		[]interface{}{value},
		&returns,
	)

	return returns
}

// A keyword, function or plain-number default, written to SQL as it is, such as `5`, `current_date` or `getdate()`.
// Experimental.
func ColumnDefault_Unquoted(value *string) ColumnDefault {
	_init_.Initialize()

	if err := validateColumnDefault_UnquotedParameters(value); err != nil {
		panic(err)
	}
	var returns ColumnDefault

	_jsii_.StaticInvoke(
		"@aws-cdk/aws-redshift-alpha.ColumnDefault",
		"unquoted",
		[]interface{}{value},
		&returns,
	)

	return returns
}

