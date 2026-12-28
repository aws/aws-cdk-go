//go:build no_runtime_type_checking

package awsbackupexternal

// Building without runtime type checking enabled, so all the below just return nil

func (c *jsiiProxy_CfnAppliancePropsMixin) validateApplyToParameters(construct constructs.IConstruct) error {
	return nil
}

func (c *jsiiProxy_CfnAppliancePropsMixin) validateSupportsParameters(construct constructs.IConstruct) error {
	return nil
}

func validateCfnAppliancePropsMixin_IsMixinParameters(x interface{}) error {
	return nil
}

func validateNewCfnAppliancePropsMixinParameters(props *CfnApplianceMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) error {
	return nil
}

